package reports

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
)

func rulesKind(s string) rules.Kind         { return rules.Kind(s) }
func rulesSchedule(s string) rules.Schedule { return rules.Schedule(s) }

// PushLogs saves a phone's changes. A log is rejected when its item is not
// on the account's lists, its day is malformed, in the future or too old,
// or it is stamped ahead of the server's clock. A change older than the
// one stored is stale and dropped: the newer change always wins.
func (s *Service) PushLogs(ctx context.Context, accountID string, logs []Log) (PushResult, error) {
	if len(logs) > MaxPushLogs {
		return PushResult{}, ErrTooMany
	}
	items, err := s.ItemsFor(ctx, accountID)
	if err != nil {
		return PushResult{}, err
	}
	visible := make(map[string]bool, len(items))
	for _, it := range items {
		visible[it.ID] = true
	}

	var res PushResult
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		res = PushResult{}
		for _, l := range logs {
			day, ok := s.validLog(l, visible)
			if !ok {
				res.Rejected++
				continue
			}
			saved, err := upsertLog(ctx, tx, accountID, day, l)
			if err != nil {
				return err
			}
			if saved {
				res.Accepted++
			} else {
				res.Stale++
			}
		}
		return nil
	})
	return res, err
}

func (s *Service) validLog(l Log, visible map[string]bool) (time.Time, bool) {
	if !visible[l.ItemID] || l.Count < 0 || l.Count > maxCount || l.ChangedAt.IsZero() {
		return time.Time{}, false
	}
	day, err := time.Parse(dayLayout, l.Day)
	if err != nil {
		return time.Time{}, false
	}
	now := s.now()
	// A day may run up to one day ahead of UTC, for time zones east of it.
	if day.After(now.AddDate(0, 0, 1)) || day.Before(now.Add(-oldestDay)) || l.ChangedAt.After(now.Add(clockSkew)) {
		return time.Time{}, false
	}
	return day, true
}

func upsertLog(ctx context.Context, tx pgx.Tx, accountID string, day time.Time, l Log) (bool, error) {
	tag, err := tx.Exec(ctx, `
		INSERT INTO daily_logs (account_id, item_id, day, done, count, jamaat, changed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (account_id, item_id, day) DO UPDATE SET done = EXCLUDED.done, count = EXCLUDED.count,
			jamaat = EXCLUDED.jamaat, changed_at = EXCLUDED.changed_at
		WHERE daily_logs.changed_at < EXCLUDED.changed_at`,
		accountID, l.ItemID, day, l.Done, l.Count, l.Jamaat, l.ChangedAt)
	return tag.RowsAffected() == 1, err
}
