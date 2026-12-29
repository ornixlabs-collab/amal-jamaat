package store

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// noticeGrace keeps an ended notice for a while, so the panel can still
// show it as ended.
const noticeGrace = 30 * 24 * time.Hour

// CleanupResult counts the rows each step removed.
type CleanupResult struct {
	Challenges, Tokens, Invites, Notices, Logs, Views int64
}

// Total is the number of rows removed in all.
func (r CleanupResult) Total() int64 {
	return r.Challenges + r.Tokens + r.Invites + r.Notices + r.Logs + r.Views
}

// Cleanup deletes what has ended: expired challenges and tokens, used up
// or expired invites, notices ended over 30 days ago, and day reports and
// report views older than the retention setting (0 keeps them forever).
func Cleanup(ctx context.Context, pool *pgxpool.Pool, now time.Time) (CleanupResult, error) {
	var res CleanupResult
	steps := []struct {
		n   *int64
		sql string
		arg any
	}{
		{&res.Challenges, `DELETE FROM auth_challenges WHERE expires_at < $1`, now},
		{&res.Tokens, `DELETE FROM auth_tokens WHERE expires_at < $1`, now},
		{&res.Invites, `DELETE FROM invites WHERE expires_at < $1 OR uses_left = 0`, now},
		{&res.Notices, `DELETE FROM notices WHERE until < $1`, now.Add(-noticeGrace)},
	}
	for _, st := range steps {
		tag, err := pool.Exec(ctx, st.sql, st.arg)
		if err != nil {
			return res, fmt.Errorf("store: cleanup: %w", err)
		}
		*st.n = tag.RowsAffected()
	}

	var keepDays int
	if err := pool.QueryRow(ctx, `SELECT report_keep_days FROM server_settings WHERE id = 1`).Scan(&keepDays); err != nil {
		return res, fmt.Errorf("store: cleanup: %w", err)
	}
	if keepDays == 0 {
		return res, nil
	}
	cutoff := now.AddDate(0, 0, -keepDays)
	tag, err := pool.Exec(ctx, `DELETE FROM daily_logs WHERE day < $1`, cutoff)
	if err != nil {
		return res, fmt.Errorf("store: cleanup: %w", err)
	}
	res.Logs = tag.RowsAffected()
	tag, err = pool.Exec(ctx, `DELETE FROM report_views WHERE viewed_at < $1`, cutoff)
	if err != nil {
		return res, fmt.Errorf("store: cleanup: %w", err)
	}
	res.Views = tag.RowsAffected()
	return res, nil
}
