package groups

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Sign-up modes.
const (
	SignupInvite = "invite"
	SignupPublic = "public"
)

// Who may create top-level groups.
const (
	CreatorsStaff  = "staff"
	CreatorsOwners = "owners"
)

const (
	maxReminders     = 10
	minKeepDays      = 30
	maxKeepDays      = 3650
	maxNoticeTitle   = 80
	maxNoticeBody    = 500
	maxNoticeLength  = 365 * 24 * time.Hour
	maxActiveNotices = 20
)

// perm names a power that Owners always have and Deputies have while the
// matching switch is on.
type perm int

const (
	permEveryday perm = iota
	permGroups
	permAdmins
)

// Settings are the ecosystem's settings.
type Settings struct {
	SignupMode       string `json:"signup_mode"`
	TopLevelCreators string `json:"top_level_creators"`
	ReminderLimit    int    `json:"reminder_limit"`
	ReportKeepDays   int    `json:"report_keep_days"`
	DeputyEveryday   bool   `json:"deputy_everyday"`
	DeputyGroups     bool   `json:"deputy_groups"`
	DeputyAdmins     bool   `json:"deputy_admins"`
}

// Notice is an app-wide message shown in the Jamaat tab until its end.
type Notice struct {
	ID    string    `json:"id"`
	Title string    `json:"title"`
	Body  string    `json:"body"`
	Until time.Time `json:"until"`
}

// Settings returns the current settings.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	if st, ok := s.cache.getSettings(time.Now()); ok {
		return st, nil
	}
	var st Settings
	err := s.pool.QueryRow(ctx, `
		SELECT signup_mode, top_level_creators, reminder_limit, report_keep_days,
		       deputy_everyday, deputy_groups, deputy_admins
		FROM server_settings WHERE id = 1`).Scan(&st.SignupMode, &st.TopLevelCreators, &st.ReminderLimit,
		&st.ReportKeepDays, &st.DeputyEveryday, &st.DeputyGroups, &st.DeputyAdmins)
	if err == nil {
		s.cache.putSettings(st, time.Now())
	}
	return st, err
}

func (st Settings) valid() bool {
	return (st.SignupMode == SignupInvite || st.SignupMode == SignupPublic) &&
		(st.TopLevelCreators == CreatorsStaff || st.TopLevelCreators == CreatorsOwners) &&
		st.ReminderLimit >= 0 && st.ReminderLimit <= maxReminders &&
		(st.ReportKeepDays == 0 || (st.ReportKeepDays >= minKeepDays && st.ReportKeepDays <= maxKeepDays))
}

// changes lists changed fields as "name=value", sorted by name.
func changes(old, cur Settings) []string {
	var out []string
	add := func(name string, a, b any) {
		if a != b {
			out = append(out, fmt.Sprintf("%s=%v", name, b))
		}
	}
	add("signup_mode", old.SignupMode, cur.SignupMode)
	add("top_level_creators", old.TopLevelCreators, cur.TopLevelCreators)
	add("reminder_limit", old.ReminderLimit, cur.ReminderLimit)
	add("report_keep_days", old.ReportKeepDays, cur.ReportKeepDays)
	add("deputy_everyday", old.DeputyEveryday, cur.DeputyEveryday)
	add("deputy_groups", old.DeputyGroups, cur.DeputyGroups)
	add("deputy_admins", old.DeputyAdmins, cur.DeputyAdmins)
	sort.Strings(out)
	return out
}

// UpdateSettings saves new settings. Owners change everything; Deputies
// change the everyday settings while allowed, never the Deputy switches.
// Each change goes to the role log.
func (s *Service) UpdateSettings(ctx context.Context, actorID string, cur Settings) error {
	if !cur.valid() {
		return ErrInvalid
	}
	old, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	if !s.HasPlatformRole(ctx, actorID, Owner) {
		if !s.staffMay(ctx, actorID, permEveryday) {
			return ErrForbidden
		}
		if old.DeputyEveryday != cur.DeputyEveryday || old.DeputyGroups != cur.DeputyGroups || old.DeputyAdmins != cur.DeputyAdmins {
			return ErrForbidden
		}
	}
	diff := changes(old, cur)
	if len(diff) == 0 {
		return nil
	}
	defer s.cache.forget()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE server_settings SET signup_mode = $1, top_level_creators = $2, reminder_limit = $3,
				report_keep_days = $4, deputy_everyday = $5, deputy_groups = $6, deputy_admins = $7 WHERE id = 1`,
			cur.SignupMode, cur.TopLevelCreators, cur.ReminderLimit, cur.ReportKeepDays,
			cur.DeputyEveryday, cur.DeputyGroups, cur.DeputyAdmins); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO role_log (actor_id, action, detail) VALUES ($1, 'settings', $2)`,
			actorID, strings.Join(diff, " "))
		return err
	})
}

// staffMay reports whether actor holds a platform power: always for
// Owners, for Deputies while the matching switch is on.
func (s *Service) staffMay(ctx context.Context, actorID string, p perm) bool {
	if s.HasPlatformRole(ctx, actorID, Owner) {
		return true
	}
	if !s.HasPlatformRole(ctx, actorID, Deputy) {
		return false
	}
	st, err := s.Settings(ctx)
	if err != nil {
		return false
	}
	switch p {
	case permEveryday:
		return st.DeputyEveryday
	case permGroups:
		return st.DeputyGroups
	case permAdmins:
		return st.DeputyAdmins
	}
	return false
}

func (s *Service) mayCreateTopLevel(ctx context.Context, actorID string) bool {
	if s.HasPlatformRole(ctx, actorID, Owner) {
		return true
	}
	st, err := s.Settings(ctx)
	return err == nil && st.TopLevelCreators == CreatorsStaff && s.staffMay(ctx, actorID, permGroups)
}

// mayNameAdmin: Owners and admins above the group always; Deputies while
// they may name admins.
func (s *Service) mayNameAdmin(ctx context.Context, actorID, groupID string) error {
	if s.HasPlatformRole(ctx, actorID, Owner) {
		return nil
	}
	if ok, err := s.isAdminOver(ctx, actorID, groupID); err != nil || ok {
		return err
	}
	if s.staffMay(ctx, actorID, permAdmins) {
		return nil
	}
	return ErrForbidden
}

// AllowNewAccount is the sign-up gate: in public mode any new key gets an
// account; in invite mode only one sent with a usable invite code.
func (s *Service) AllowNewAccount(ctx context.Context, inviteCode string) error {
	st, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	if st.SignupMode == SignupPublic {
		return nil
	}
	if inviteCode == "" {
		return ErrInviteRequired
	}
	var ok bool
	err = s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM invites i JOIN groups g ON g.id = i.group_id
			WHERE i.code_hash = $1 AND i.uses_left > 0 AND i.expires_at > $2 AND NOT g.frozen)`,
		hashCode(inviteCode), s.now()).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInviteRequired
	}
	return nil
}

// CreateNotice adds an app-wide notice. Owners, and Deputies while they
// may change everyday settings.
func (s *Service) CreateNotice(ctx context.Context, actorID, title, body string, until time.Time) (Notice, error) {
	title, err := cleanName(title, maxNoticeTitle)
	if err != nil {
		return Notice{}, err
	}
	body = strings.TrimSpace(body)
	now := s.now()
	if utf8.RuneCountInString(body) > maxNoticeBody || !until.After(now) || until.Sub(now) > maxNoticeLength {
		return Notice{}, ErrInvalid
	}
	if !s.staffMay(ctx, actorID, permEveryday) {
		return Notice{}, ErrForbidden
	}
	id, err := newID()
	if err != nil {
		return Notice{}, err
	}
	n := Notice{ID: id, Title: title, Body: body, Until: until.UTC()}
	_, err = s.pool.Exec(ctx, `INSERT INTO notices (id, title, body, until, created_by) VALUES ($1, $2, $3, $4, $5)`,
		n.ID, n.Title, n.Body, n.Until, actorID)
	if err != nil {
		return Notice{}, err
	}
	return n, nil
}

// ActiveNotices lists notices that have not ended, the soonest ending first.
func (s *Service) ActiveNotices(ctx context.Context) ([]Notice, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, title, body, until FROM notices WHERE until > $1 ORDER BY until, id LIMIT $2`,
		s.now(), maxActiveNotices)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Notice, error) {
		var n Notice
		err := r.Scan(&n.ID, &n.Title, &n.Body, &n.Until)
		n.Until = n.Until.UTC()
		return n, err
	})
}

// DeleteNotice ends a notice now.
func (s *Service) DeleteNotice(ctx context.Context, actorID, noticeID string) error {
	if !s.staffMay(ctx, actorID, permEveryday) {
		return ErrForbidden
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM notices WHERE id = $1`, noticeID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
