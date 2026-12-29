// Package groups holds the group tree, platform roles, memberships and
// invites, and decides who may see or change what.
package groups

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PlatformRole is a role over the whole ecosystem.
type PlatformRole string

const (
	Owner  PlatformRole = "owner"
	Deputy PlatformRole = "deputy"
)

// GroupRole is a role in one group and the groups below it.
type GroupRole string

const (
	Member GroupRole = "member"
	Admin  GroupRole = "admin"
)

const (
	maxGroupName   = 80
	maxDisplayName = 40
	idBytes        = 16
)

var (
	ErrForbidden     = errors.New("groups: not allowed")
	ErrNotFound      = errors.New("groups: not found")
	ErrLastOwner     = errors.New("groups: the platform must keep at least one owner")
	ErrCycle         = errors.New("groups: a group cannot move under itself")
	ErrInviteInvalid = errors.New("groups: invite unknown, used up or expired")
	ErrFrozen        = errors.New("groups: group is frozen")
	ErrInvalid       = errors.New("groups: invalid input")
	// ErrInviteRequired: sign-up is invite only and no usable code was sent.
	ErrInviteRequired = errors.New("groups: sign-up needs an invite code")
)

// Group is one node of the tree. ParentID is empty for a top-level group.
type Group struct {
	ID       string
	Name     string
	ParentID string
	Frozen   bool
}

// Service runs every group action and its access check.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// NewService builds a Service. now is the clock, so tests can move time.
func NewService(pool *pgxpool.Pool, now func() time.Time) *Service {
	return &Service{pool: pool, now: now}
}

func newID() (string, error) {
	b := make([]byte, idBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// cleanName trims a name and checks its length in characters.
func cleanName(s string, max int) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n == 0 || n > max {
		return "", ErrInvalid
	}
	return s, nil
}

// HasPlatformRole reports whether account holds role. A failed query
// counts as no.
func (s *Service) HasPlatformRole(ctx context.Context, accountID string, role PlatformRole) bool {
	var ok bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM platform_roles WHERE account_id = $1 AND role = $2)`,
		accountID, string(role)).Scan(&ok)
	return err == nil && ok
}

func (s *Service) isPlatformStaff(ctx context.Context, accountID string) bool {
	return s.HasPlatformRole(ctx, accountID, Owner) || s.HasPlatformRole(ctx, accountID, Deputy)
}

// isAdminOver reports whether account is admin of groupID or of any group
// above it.
func (s *Service) isAdminOver(ctx context.Context, accountID, groupID string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM memberships m
			JOIN group_paths p ON p.ancestor_id = m.group_id
			WHERE m.account_id = $1 AND m.role = 'admin' AND p.descendant_id = $2)`,
		accountID, groupID).Scan(&ok)
	return ok, err
}

// canManage: platform staff anywhere, admins at or above the group.
func (s *Service) canManage(ctx context.Context, actorID, groupID string) error {
	if err := s.groupExists(ctx, groupID); err != nil {
		return err
	}
	if s.staffMay(ctx, actorID, permGroups) {
		return nil
	}
	ok, err := s.isAdminOver(ctx, actorID, groupID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}
	return nil
}

func (s *Service) groupExists(ctx context.Context, groupID string) error {
	var ok bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1)`, groupID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

// IsMember reports whether account belongs to the group, in any role.
func (s *Service) IsMember(ctx context.Context, accountID, groupID string) bool {
	var ok bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM memberships WHERE account_id = $1 AND group_id = $2)`,
		accountID, groupID).Scan(&ok)
	return err == nil && ok
}

// CanViewReport: own data; Owners and Deputies see everyone; an admin sees
// every member of their group and of every group below it.
func (s *Service) CanViewReport(ctx context.Context, viewerID, targetID string) (bool, error) {
	if viewerID == targetID || s.isPlatformStaff(ctx, viewerID) {
		return true, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM memberships admin
			JOIN group_paths p ON p.ancestor_id = admin.group_id
			JOIN memberships target ON target.group_id = p.descendant_id
			WHERE admin.account_id = $1 AND admin.role = 'admin' AND target.account_id = $2)`,
		viewerID, targetID).Scan(&ok)
	return ok, err
}

func (s *Service) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, fn)
}

// CanManage returns nil if actor may manage the group (platform staff, or
// an admin at or above it), ErrNotFound or ErrForbidden otherwise.
func (s *Service) CanManage(ctx context.Context, actorID, groupID string) error {
	return s.canManage(ctx, actorID, groupID)
}
