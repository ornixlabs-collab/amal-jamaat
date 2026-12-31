package groups

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// LogEntry is one line of the role log.
type LogEntry struct {
	ActorID  string
	TargetID string
	Action   string
	Detail   string
	At       time.Time
}

// BootstrapOwner makes account the first Owner, only while no Owner exists.
// The server calls it at start with the account named in its config.
func (s *Service) BootstrapOwner(ctx context.Context, accountID string) error {
	defer s.cache.forget()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `LOCK TABLE platform_roles IN EXCLUSIVE MODE`); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO platform_roles (account_id, role)
			SELECT $1, 'owner' WHERE NOT EXISTS (SELECT 1 FROM platform_roles WHERE role = 'owner')`, accountID)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return logRole(ctx, tx, "", accountID, "bootstrap owner")
	})
}

// GrantPlatformRole: only Owners give platform roles.
func (s *Service) GrantPlatformRole(ctx context.Context, actorID, targetID string, role PlatformRole) error {
	defer s.cache.forget()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAsOwner(ctx, tx, actorID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO platform_roles (account_id, role, given_by) VALUES ($1, $2, $3)
			ON CONFLICT DO NOTHING`, targetID, string(role), actorID)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return logRole(ctx, tx, actorID, targetID, "grant "+string(role))
	})
}

// RevokePlatformRole: only Owners remove platform roles, and the last
// Owner always stays.
func (s *Service) RevokePlatformRole(ctx context.Context, actorID, targetID string, role PlatformRole) error {
	defer s.cache.forget()
	return s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockAsOwner(ctx, tx, actorID); err != nil {
			return err
		}
		if role == Owner {
			var owners int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM platform_roles WHERE role = 'owner'`).Scan(&owners); err != nil {
				return err
			}
			if owners <= 1 {
				return ErrLastOwner
			}
		}
		tag, err := tx.Exec(ctx, `DELETE FROM platform_roles WHERE account_id = $1 AND role = $2`, targetID, string(role))
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return logRole(ctx, tx, actorID, targetID, "revoke "+string(role))
	})
}

// RoleLog returns the newest entries first. Owners and Deputies only.
func (s *Service) RoleLog(ctx context.Context, actorID string, limit int) ([]LogEntry, error) {
	if !s.isPlatformStaff(ctx, actorID) {
		return nil, ErrForbidden
	}
	rows, err := s.pool.Query(ctx, `
		SELECT coalesce(actor_id, ''), coalesce(target_id, ''), action, detail, created_at
		FROM role_log ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (LogEntry, error) {
		var e LogEntry
		err := r.Scan(&e.ActorID, &e.TargetID, &e.Action, &e.Detail, &e.At)
		return e, err
	})
}

// lockAsOwner takes the role table's lock, so role changes run one at a
// time, then checks that actor is an Owner. The check and the change see
// the same roles: an Owner demoted a moment earlier cannot still act.
func lockAsOwner(ctx context.Context, tx pgx.Tx, actorID string) error {
	if _, err := tx.Exec(ctx, `LOCK TABLE platform_roles IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return err
	}
	var ok bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM platform_roles WHERE account_id = $1 AND role = 'owner')`,
		actorID).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return ErrForbidden
	}
	return nil
}

func logRole(ctx context.Context, tx pgx.Tx, actorID, targetID, action string) error {
	_, err := tx.Exec(ctx, `INSERT INTO role_log (actor_id, target_id, action) VALUES (nullif($1, ''), nullif($2, ''), $3)`,
		actorID, targetID, action)
	return err
}

// RoleHolder is one account holding one platform role. DisplayName is its
// name in any group it is in, empty when it is in none.
type RoleHolder struct {
	AccountID   string       `json:"account_id"`
	Role        PlatformRole `json:"role"`
	DisplayName string       `json:"display_name"`
	GivenBy     string       `json:"given_by"`
	GivenAt     time.Time    `json:"given_at"`
}

// PlatformRoleHolders lists every Owner and Deputy, Owners first, oldest
// first. Owners and Deputies only.
func (s *Service) PlatformRoleHolders(ctx context.Context, actorID string) ([]RoleHolder, error) {
	if !s.isPlatformStaff(ctx, actorID) {
		return nil, ErrForbidden
	}
	rows, err := s.pool.Query(ctx, `
		SELECT r.account_id, r.role,
		       coalesce((SELECT m.display_name FROM memberships m WHERE m.account_id = r.account_id
		                 ORDER BY m.joined_at LIMIT 1), ''),
		       coalesce(r.given_by, ''), r.given_at
		FROM platform_roles r
		ORDER BY r.role = 'deputy', r.given_at, r.account_id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (RoleHolder, error) {
		var h RoleHolder
		var role string
		err := r.Scan(&h.AccountID, &role, &h.DisplayName, &h.GivenBy, &h.GivenAt)
		h.Role = PlatformRole(role)
		return h, err
	})
}
