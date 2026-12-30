package reports

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// ChangeSet is what changed on the account's lists since a time.
type ChangeSet struct {
	Items      []Item
	ServerTime time.Time
}

// Changes returns items on the account's lists changed after since,
// deleted ones included and flagged. The phone keeps ServerTime and sends
// it as since next time. After joining or leaving a group the phone asks
// for everything again (since = zero time).
func (s *Service) Changes(ctx context.Context, accountID string, since time.Time) (ChangeSet, error) {
	now := s.now()
	rows, err := s.pool.Query(ctx, `
		SELECT `+itemColumns+`, i.deleted FROM amal_items i
		WHERE i.updated_at > $2 AND (i.account_id = $1 OR i.group_id IN (
			SELECT p.ancestor_id FROM memberships m
			JOIN group_paths p ON p.descendant_id = m.group_id
			WHERE m.account_id = $1))
		ORDER BY i.updated_at, i.id`, accountID, since)
	if err != nil {
		return ChangeSet{}, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Item, error) {
		var it Item
		var kind, schedule string
		err := r.Scan(&it.ID, &it.Name, &kind, &it.Target, &schedule, &it.Days, &it.Required, &it.Key, &it.Category, &it.Own, &it.Deleted)
		it.Kind, it.Schedule = rulesKind(kind), rulesSchedule(schedule)
		return it, err
	})
	return ChangeSet{Items: items, ServerTime: now}, err
}
