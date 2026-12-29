package groups

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	// codeAlphabet leaves out 0, 1, I, L, O and U, which are easy to misread.
	codeAlphabet = "23456789ABCDEFGHJKMNPQRSTVWXYZ"
	codeLength   = 10
	maxInviteUse = 1000
	maxInviteTTL = 30 * 24 * time.Hour
)

// Invite is a new invite code. Code is shown once; only its hash is stored.
type Invite struct {
	Code      string
	ExpiresAt time.Time
}

// CreateInvite makes a code for a group, for a number of uses, valid for
// ttl. Only Owners, Deputies and admins at or above the group.
func (s *Service) CreateInvite(ctx context.Context, actorID, groupID string, uses int, ttl time.Duration) (Invite, error) {
	if uses < 1 || uses > maxInviteUse || ttl <= 0 || ttl > maxInviteTTL {
		return Invite{}, ErrInvalid
	}
	if err := s.canManage(ctx, actorID, groupID); err != nil {
		return Invite{}, err
	}
	code, err := newCode()
	if err != nil {
		return Invite{}, err
	}
	inv := Invite{Code: code, ExpiresAt: s.now().Add(ttl).UTC()}
	_, err = s.pool.Exec(ctx, `INSERT INTO invites (code_hash, group_id, created_by, uses_left, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		hashCode(code), groupID, actorID, uses, inv.ExpiresAt)
	if err != nil {
		return Invite{}, err
	}
	return inv, nil
}

// RedeemInvite joins the account to the invite's group as a member.
func (s *Service) RedeemInvite(ctx context.Context, accountID, code, displayName string) error {
	name, err := cleanName(displayName, maxDisplayName)
	if err != nil {
		return err
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		var groupID string
		var frozen bool
		err := tx.QueryRow(ctx, `
			UPDATE invites i SET uses_left = uses_left - 1
			FROM groups g
			WHERE i.code_hash = $1 AND i.uses_left > 0 AND i.expires_at > $2 AND g.id = i.group_id
			RETURNING i.group_id, g.frozen`, hashCode(code), s.now()).Scan(&groupID, &frozen)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInviteInvalid
		}
		if err != nil {
			return err
		}
		if frozen {
			return ErrFrozen
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO memberships (account_id, group_id, role, display_name) VALUES ($1, $2, 'member', $3)
			ON CONFLICT (account_id, group_id) DO NOTHING`, accountID, groupID, name)
		return err
	})
}

func newCode() (string, error) {
	b := make([]byte, codeLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, codeLength)
	for i, v := range b {
		out[i] = codeAlphabet[int(v)%len(codeAlphabet)]
	}
	return string(out[:5]) + "-" + string(out[5:]), nil
}

// hashCode ignores case, spaces and dashes, so a code typed by hand matches.
func hashCode(code string) string {
	norm := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	sum := sha256.Sum256([]byte(norm))
	return hex.EncodeToString(sum[:])
}
