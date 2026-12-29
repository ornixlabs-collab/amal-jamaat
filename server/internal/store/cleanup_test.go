package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func cleanPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func count(t *testing.T, pool *pgxpool.Pool, table string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestCleanupRemovesOnlyWhatHasEnded(t *testing.T) {
	pool := cleanPool(t)
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	past, future := now.Add(-time.Minute), now.Add(time.Minute)
	key := make([]byte, 32)
	exec(t, pool, `INSERT INTO accounts (id, public_key) VALUES ('acct', $1)`, key)
	exec(t, pool, `INSERT INTO groups (id, name) VALUES ('g', 'G')`)
	exec(t, pool, `INSERT INTO amal_items (id, group_id, name, kind, schedule) VALUES ('item-0001', 'g', 'Fajr', 'check', 'daily')`)

	exec(t, pool, `INSERT INTO auth_challenges VALUES ('old', 'n', $1), ('new', 'n', $2)`, past, future)
	exec(t, pool, `INSERT INTO auth_tokens VALUES ('old', 'acct', $1), ('new', 'acct', $2)`, past, future)
	exec(t, pool, `INSERT INTO invites VALUES ('expired', 'g', NULL, 3, $1), ('used', 'g', NULL, 0, $2), ('live', 'g', NULL, 1, $2)`, past, future)
	exec(t, pool, `INSERT INTO notices (id, title, until) VALUES ('long-gone', 'A', $1), ('just-ended', 'B', $2), ('live', 'C', $3)`,
		now.AddDate(0, 0, -31), past, future)
	// Reports are kept 730 days by default.
	exec(t, pool, `INSERT INTO daily_logs (account_id, item_id, day, changed_at) VALUES ('acct', 'item-0001', $1, $3), ('acct', 'item-0001', $2, $3)`,
		now.AddDate(0, 0, -731), now.AddDate(0, 0, -10), now)
	exec(t, pool, `INSERT INTO report_views (viewer_id, target_id, day, viewed_at) VALUES (NULL, 'acct', $1, $2), (NULL, 'acct', $3, $4)`,
		now.AddDate(0, 0, -731), now.AddDate(0, 0, -731), now.AddDate(0, 0, -10), now.AddDate(0, 0, -10))

	got, err := Cleanup(context.Background(), pool, now)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]int{"auth_challenges": 1, "auth_tokens": 1, "invites": 1, "notices": 2, "daily_logs": 1, "report_views": 1}
	for table, n := range want {
		if c := count(t, pool, table); c != n {
			t.Errorf("%s: %d rows left, want %d", table, c, n)
		}
	}
	if got.Total() != 7 {
		t.Errorf("removed %+v, want 7 in all", got)
	}
}

func TestCleanupKeepsReportsForeverWhenAsked(t *testing.T) {
	pool := cleanPool(t)
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	key := make([]byte, 32)
	exec(t, pool, `INSERT INTO accounts (id, public_key) VALUES ('acct', $1)`, key)
	exec(t, pool, `INSERT INTO groups (id, name) VALUES ('g', 'G')`)
	exec(t, pool, `INSERT INTO amal_items (id, group_id, name, kind, schedule) VALUES ('item-0001', 'g', 'Fajr', 'check', 'daily')`)
	exec(t, pool, `INSERT INTO daily_logs (account_id, item_id, day, changed_at) VALUES ('acct', 'item-0001', $1, $2)`, now.AddDate(-5, 0, 0), now)
	exec(t, pool, `UPDATE server_settings SET report_keep_days = 0`)

	if _, err := Cleanup(context.Background(), pool, now); err != nil {
		t.Fatal(err)
	}

	if c := count(t, pool, "daily_logs"); c != 1 {
		t.Errorf("keep forever removed reports: %d left", c)
	}
}
