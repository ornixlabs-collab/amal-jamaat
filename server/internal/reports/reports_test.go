package reports

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/rules"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/store"
)

type fixture struct {
	t      *testing.T
	ctx    context.Context
	svc    *Service
	groups *groups.Service
	pg     *store.Postgres
	now    time.Time
}

func setup(t *testing.T) *fixture {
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
	if err := store.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, ctx: ctx, pg: store.NewPostgres(pool), now: time.Date(2026, 12, 25, 14, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return f.now }
	f.groups = groups.NewService(pool, clock)
	f.svc = NewService(pool, f.groups, clock)
	return f
}

func (f *fixture) account(id string) {
	f.t.Helper()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if err := f.pg.CreateAccount(id, pub); err != nil {
		f.t.Fatal(err)
	}
}

func check[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

// world: Owner karim; Masjid (admin yusuf) > Circle (member ali); Sisters
// (member zainab). Masjid's list has fajr (required) and quran (counter).
type world struct {
	f                   *fixture
	masjid, circle, sis groups.Group
	fajr, quran         string
}

func newWorld(t *testing.T) *world {
	f := setup(t)
	for _, id := range []string{"karim", "yusuf", "ali", "zainab"} {
		f.account(id)
	}
	noErr(t, f.groups.BootstrapOwner(f.ctx, "karim"))
	w := &world{f: f}
	w.masjid = check(f.groups.CreateGroup(f.ctx, "karim", "Masjid", ""))(t)
	w.circle = check(f.groups.CreateGroup(f.ctx, "karim", "Circle", w.masjid.ID))(t)
	w.sis = check(f.groups.CreateGroup(f.ctx, "karim", "Sisters", ""))(t)
	noErr(t, f.groups.AddMember(f.ctx, "karim", w.masjid.ID, "yusuf", "Yusuf", groups.Admin))
	noErr(t, f.groups.AddMember(f.ctx, "karim", w.circle.ID, "ali", "Ali", groups.Member))
	noErr(t, f.groups.AddMember(f.ctx, "karim", w.sis.ID, "zainab", "Zainab", groups.Member))
	w.fajr = check(f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Fajr", Kind: rules.Check, Schedule: rules.Daily, Required: true}))(t).ID
	w.quran = check(f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Quran pages", Kind: rules.Counter, Target: 2, Schedule: rules.Daily}))(t).ID
	return w
}

func TestMembersGetTheListsOfTheirGroupsAndTheGroupsAbove(t *testing.T) {
	w := newWorld(t)
	f := w.f

	ali := check(f.svc.ItemsFor(f.ctx, "ali"))(t)
	zainab := check(f.svc.ItemsFor(f.ctx, "zainab"))(t)

	if len(ali) != 2 {
		t.Errorf("ali should get Masjid's 2 items through Circle, got %d", len(ali))
	}
	if len(zainab) != 0 {
		t.Errorf("zainab is in another tree, got %d items", len(zainab))
	}
}

func TestOnlyAdminsAboveSetAGroupsList(t *testing.T) {
	w := newWorld(t)
	f := w.f

	_, err := f.svc.PutGroupItem(f.ctx, "ali", w.circle.ID, Item{Name: "X", Kind: rules.Check, Schedule: rules.Daily})
	wantErr(t, err, groups.ErrForbidden)
	_, err = f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "", Kind: rules.Check, Schedule: rules.Daily})
	wantErr(t, err, ErrInvalid)
	_, err = f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Fast", Kind: rules.Check, Schedule: rules.Days, Days: []int{1, 9}})
	wantErr(t, err, ErrInvalid)
}

func TestAMemberAddsOwnSharedItems(t *testing.T) {
	w := newWorld(t)
	f := w.f

	own := check(f.svc.PutOwnItem(f.ctx, "ali", Item{ID: "ali-own-0001", Name: "Duha", Kind: rules.Check, Schedule: rules.Daily}))(t)
	_, err := f.svc.PutOwnItem(f.ctx, "zainab", Item{ID: "ali-own-0001", Name: "Steal", Kind: rules.Check, Schedule: rules.Daily})

	wantErr(t, err, ErrForbidden)
	if own.ID != "ali-own-0001" || len(check(f.svc.ItemsFor(f.ctx, "ali"))(t)) != 3 {
		t.Error("ali's own item should join the group list")
	}
}

func TestPushKeepsTheNewerChange(t *testing.T) {
	w := newWorld(t)
	f := w.f
	early, late := f.now.Add(-time.Hour), f.now.Add(-time.Minute)

	res := check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, ChangedAt: late},
	}))(t)
	res2 := check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: false, ChangedAt: early},
	}))(t)

	if res.Accepted != 1 || res2.Accepted != 0 || res2.Stale != 1 {
		t.Errorf("results = %+v then %+v", res, res2)
	}
	rep := check(f.svc.DayReport(f.ctx, "ali", "ali", "2026-12-25"))(t)
	if rep.Score.Done != 1 {
		t.Errorf("the older change must not win: %+v", rep.Score)
	}
}

func TestPushRejectsItemsTheAccountCannotSeeAndBadDays(t *testing.T) {
	w := newWorld(t)
	f := w.f
	stamp := f.now.Add(-time.Minute)

	res := check(f.svc.PushLogs(f.ctx, "zainab", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, ChangedAt: stamp},         // not her list
		{ItemID: "nope-0000000", Day: "2026-12-25", Done: true, ChangedAt: stamp}, // no such item
	}))(t)
	res2 := check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-27", Done: true, ChangedAt: stamp},                     // in the future
		{ItemID: w.fajr, Day: "2025-01-01", Done: true, ChangedAt: stamp},                     // too old
		{ItemID: w.fajr, Day: "25-12-2026", Done: true, ChangedAt: stamp},                     // malformed
		{ItemID: w.fajr, Day: "2026-12-24", Done: true, ChangedAt: f.now.Add(48 * time.Hour)}, // stamped in the future
	}))(t)

	if res.Rejected != 2 || res.Accepted != 0 {
		t.Errorf("zainab = %+v", res)
	}
	if res2.Rejected != 4 || res2.Accepted != 0 {
		t.Errorf("ali = %+v", res2)
	}
}

func TestPushHasALimit(t *testing.T) {
	w := newWorld(t)
	logs := make([]Log, MaxPushLogs+1)

	_, err := w.f.svc.PushLogs(w.f.ctx, "ali", logs)

	wantErr(t, err, ErrTooMany)
}

func TestDayReportScoresWithTheSharedRulesAndLogsTheView(t *testing.T) {
	w := newWorld(t)
	f := w.f
	stamp := f.now.Add(-time.Minute)
	check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, Jamaat: true, ChangedAt: stamp},
		{ItemID: w.quran, Day: "2026-12-25", Count: 1, ChangedAt: stamp},
	}))(t)

	rep := check(f.svc.DayReport(f.ctx, "yusuf", "ali", "2026-12-25"))(t)

	if rep.Score != (rules.Score{Done: 1, Total: 2}) {
		t.Errorf("score = %+v, want 1 of 2 (quran 1 of 2 pages is not done)", rep.Score)
	}
	if len(rep.Entries) != 2 || !rep.Entries[0].Jamaat && !rep.Entries[1].Jamaat {
		t.Errorf("entries = %+v", rep.Entries)
	}
	views := check(f.svc.ViewsOf(f.ctx, "ali", 10))(t)
	if len(views) != 1 || views[0].ViewerID != "yusuf" || views[0].Day != "2026-12-25" {
		t.Errorf("views = %+v", views)
	}
}

func TestReportsFollowTheTreeAndOwnViewsAreNotLogged(t *testing.T) {
	w := newWorld(t)
	f := w.f

	_, err := f.svc.DayReport(f.ctx, "zainab", "ali", "2026-12-25")
	wantErr(t, err, groups.ErrForbidden)
	check(f.svc.DayReport(f.ctx, "ali", "ali", "2026-12-25"))(t)
	check(f.svc.DayReport(f.ctx, "karim", "ali", "2026-12-25"))(t)

	views := check(f.svc.ViewsOf(f.ctx, "ali", 10))(t)
	if len(views) != 1 || views[0].ViewerID != "karim" {
		t.Errorf("only karim's view should be logged, got %+v", views)
	}
}

func TestDeletedItemsLeaveTheListAndTheScore(t *testing.T) {
	w := newWorld(t)
	f := w.f

	noErr(t, f.svc.DeleteGroupItem(f.ctx, "yusuf", w.masjid.ID, w.quran))
	rep := check(f.svc.DayReport(f.ctx, "ali", "ali", "2026-12-25"))(t)

	if rep.Score.Total != 1 || len(check(f.svc.ItemsFor(f.ctx, "ali"))(t)) != 1 {
		t.Errorf("after delete: %+v", rep.Score)
	}
	wantErr(t, f.svc.DeleteGroupItem(f.ctx, "ali", w.masjid.ID, w.fajr), groups.ErrForbidden)
}
