package groups

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// LeaveGroup takes the account out of a group. If it then belongs to no
// group and holds no platform role, the account and everything stored for
// it are deleted, and LeaveGroup reports true.
func (s *Service) LeaveGroup(ctx context.Context, accountID, groupID string) (bool, error) {
	return s.removeMembership(ctx, accountID, groupID)
}

// RemoveMember takes target out of a group. Admins at or above the group,
// Owners and Deputies. Like leaving, a last membership deletes the account.
func (s *Service) RemoveMember(ctx context.Context, actorID, groupID, targetID string) (bool, error) {
	if err := s.canManage(ctx, actorID, groupID); err != nil {
		return false, err
	}
	return s.removeMembership(ctx, targetID, groupID)
}

// AccountExists reports whether the account is still stored.
func (s *Service) AccountExists(ctx context.Context, accountID string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts WHERE id = $1)`, accountID).Scan(&ok)
	return ok, err
}

func (s *Service) removeMembership(ctx context.Context, accountID, groupID string) (bool, error) {
	var deleted bool
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM memberships WHERE account_id = $1 AND group_id = $2`, accountID, groupID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		tag, err = tx.Exec(ctx, `
			DELETE FROM accounts a WHERE a.id = $1
			  AND NOT EXISTS (SELECT 1 FROM memberships WHERE account_id = $1)
			  AND NOT EXISTS (SELECT 1 FROM platform_roles WHERE account_id = $1)`, accountID)
		deleted = tag.RowsAffected() == 1
		return err
	})
	return deleted, err
}
