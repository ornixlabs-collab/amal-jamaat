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

func TestOwnItemsAreFlaggedAndUnsharingErasesThem(t *testing.T) {
	w := newWorld(t)
	f := w.f
	check(f.svc.PutOwnItem(f.ctx, "ali", Item{ID: "ali-own-0001", Name: "Duha", Kind: rules.Check, Schedule: rules.Daily}))(t)
	check(f.svc.PushLogs(f.ctx, "ali", []Log{{ItemID: "ali-own-0001", Day: "2026-12-25", Done: true, ChangedAt: f.now.Add(-time.Minute)}}))(t)

	set := check(f.svc.Changes(f.ctx, "ali", time.Time{}))(t)
	own := 0
	for _, it := range set.Items {
		if it.Own {
			own++
			if it.ID != "ali-own-0001" {
				t.Errorf("own flag on %s", it.ID)
			}
		}
	}
	if own != 1 {
		t.Errorf("want 1 own item flagged, got %d", own)
	}

	wantErr(t, f.svc.DeleteOwnItem(f.ctx, "zainab", "ali-own-0001"), ErrForbidden)
	noErr(t, f.svc.DeleteOwnItem(f.ctx, "ali", "ali-own-0001"))

	var items, logs int
	noErr(t, f.svc.pool.QueryRow(f.ctx, `SELECT count(*) FROM amal_items WHERE id = 'ali-own-0001'`).Scan(&items))
	noErr(t, f.svc.pool.QueryRow(f.ctx, `SELECT count(*) FROM daily_logs WHERE item_id = 'ali-own-0001'`).Scan(&logs))
	if items != 0 || logs != 0 {
		t.Errorf("unsharing should erase the item and its logs, left %d items %d logs", items, logs)
	}
	wantErr(t, f.svc.DeleteOwnItem(f.ctx, "ali", w.fajr), ErrForbidden)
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
	if views[0].ViewerName != "Yusuf" || views[0].ViewerRole != "admin" {
		t.Errorf("viewer = %q %q, want Yusuf admin (his name in the group above ali's)", views[0].ViewerName, views[0].ViewerRole)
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
	if views[0].ViewerName != "" || views[0].ViewerRole != "owner" {
		t.Errorf("viewer = %q %q, want no name and the owner role", views[0].ViewerName, views[0].ViewerRole)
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

func TestGroupReportListsEveryoneBelowLowestFirst(t *testing.T) {
	w := newWorld(t)
	f := w.f
	f.account("omar")
	noErr(t, f.groups.AddMember(f.ctx, "karim", w.masjid.ID, "omar", "Omar", groups.Member))
	stamp := f.now.Add(-time.Minute)
	check(f.svc.PushLogs(f.ctx, "omar", []Log{
		{ItemID: w.fajr, Day: "2026-12-24", Done: true, ChangedAt: stamp},
		{ItemID: w.quran, Day: "2026-12-24", Count: 2, ChangedAt: stamp},
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, ChangedAt: stamp},
	}))(t)
	check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, ChangedAt: stamp},
	}))(t)

	rep := check(f.svc.GroupReport(f.ctx, "yusuf", w.masjid.ID, "2026-12-24", "2026-12-25"))(t)

	names := []string{}
	for _, m := range rep.Members {
		names = append(names, m.DisplayName)
	}
	// ali 1/4, yusuf 0/4 (admin, logs nothing), omar 3/4: lowest ratio first,
	// and yusuf with nothing logged comes first of all.
	if len(rep.Members) != 3 || rep.Members[0].DisplayName != "Yusuf" || rep.Members[1].DisplayName != "Ali" || rep.Members[2].DisplayName != "Omar" {
		t.Fatalf("members = %v", names)
	}
	if rep.Members[2].Score != (rules.Score{Done: 3, Total: 4}) || rep.Members[2].DaysActive != 2 {
		t.Errorf("omar = %+v", rep.Members[2])
	}
	if rep.Members[1].GroupID != w.circle.ID {
		t.Errorf("ali is in Circle, got group %q", rep.Members[1].GroupID)
	}
	if len(rep.SubGroups) != 1 || rep.SubGroups[0].Name != "Circle" || rep.SubGroups[0].Members != 1 || rep.SubGroups[0].Score != (rules.Score{Done: 1, Total: 4}) {
		t.Errorf("sub-groups = %+v", rep.SubGroups)
	}
	if rep.Score != (rules.Score{Done: 4, Total: 12}) {
		t.Errorf("group total = %+v", rep.Score)
	}
}

func TestGroupReportAccessAndRange(t *testing.T) {
	w := newWorld(t)
	f := w.f

	_, err := f.svc.GroupReport(f.ctx, "ali", w.masjid.ID, "2026-12-25", "2026-12-25")
	wantErr(t, err, groups.ErrForbidden)
	_, err = f.svc.GroupReport(f.ctx, "yusuf", w.masjid.ID, "2026-12-25", "2026-12-24")
	wantErr(t, err, ErrInvalid)
	_, err = f.svc.GroupReport(f.ctx, "yusuf", w.masjid.ID, "2026-11-01", "2026-12-25")
	wantErr(t, err, ErrInvalid)
	if views := check(f.svc.ViewsOf(f.ctx, "ali", 10))(t); len(views) != 0 {
		t.Errorf("a group summary is not a report view, got %+v", views)
	}
}

func TestChangesReturnsItemsChangedSinceIncludingDeleted(t *testing.T) {
	w := newWorld(t)
	f := w.f
	since := f.now
	f.now = f.now.Add(time.Hour)
	noErr(t, f.svc.DeleteGroupItem(f.ctx, "yusuf", w.masjid.ID, w.quran))
	check(f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Tahajjud", Kind: rules.Check, Schedule: rules.Daily}))(t)

	ch := check(f.svc.Changes(f.ctx, "ali", since))(t)

	if len(ch.Items) != 2 {
		t.Fatalf("changes = %+v", ch.Items)
	}
	deleted := 0
	for _, it := range ch.Items {
		if it.Deleted {
			deleted++
			if it.ID != w.quran {
				t.Errorf("wrong deleted item %+v", it)
			}
		}
	}
	if deleted != 1 || !ch.ServerTime.Equal(f.now) {
		t.Errorf("deleted=%d server time=%v", deleted, ch.ServerTime)
	}
	if none := check(f.svc.Changes(f.ctx, "zainab", since))(t); len(none.Items) != 0 {
		t.Errorf("zainab sees changes outside her tree: %+v", none.Items)
	}
}

func TestGroupReportLeavesOutRemovedItems(t *testing.T) {
	w := newWorld(t)
	f := w.f
	noErr(t, f.svc.DeleteGroupItem(f.ctx, "yusuf", w.masjid.ID, w.quran))
	check(f.svc.PushLogs(f.ctx, "ali", []Log{
		{ItemID: w.fajr, Day: "2026-12-25", Done: true, ChangedAt: f.now.Add(-time.Minute)},
	}))(t)

	rep := check(f.svc.GroupReport(f.ctx, "yusuf", w.masjid.ID, "2026-12-25", "2026-12-25"))(t)

	for _, m := range rep.Members {
		if m.DisplayName == "Ali" && m.Score != (rules.Score{Done: 1, Total: 1}) {
			t.Errorf("ali = %+v, want 1/1 with Quran removed", m.Score)
		}
	}
}

func TestGroupItemsCarryAStandardKeyAndCategory(t *testing.T) {
	w := newWorld(t)
	f := w.f

	it := check(f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Fajr in jamaat", Kind: rules.Check, Schedule: rules.Daily, Key: "fajr", Category: "fard_salah"}))(t)
	plain := check(f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, Item{Name: "Visit a sick brother", Kind: rules.Check, Schedule: rules.Weekly}))(t)

	if it.Key != "fajr" || it.Category != "fard_salah" {
		t.Errorf("item = %+v", it)
	}
	if plain.Key != "" || plain.Category != "tazkiyah" {
		t.Errorf("an item with no key or category = %+v, want no key and tazkiyah", plain)
	}
	ch := check(f.svc.Changes(f.ctx, "ali", time.Time{}))(t)
	found := false
	for _, c := range ch.Items {
		if c.ID == it.ID {
			found = c.Key == "fajr" && c.Category == "fard_salah"
		}
	}
	if !found {
		t.Errorf("changes lost the key or category: %+v", ch.Items)
	}
	for _, bad := range []Item{
		{Name: "x", Kind: rules.Check, Schedule: rules.Daily, Key: "Fajr!"},
		{Name: "x", Kind: rules.Check, Schedule: rules.Daily, Category: "sports"},
	} {
		_, err := f.svc.PutGroupItem(f.ctx, "yusuf", w.masjid.ID, bad)
		wantErr(t, err, ErrInvalid)
	}
}
