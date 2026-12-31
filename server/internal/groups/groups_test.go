package groups

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/store"
)

type fixture struct {
	t   *testing.T
	ctx context.Context
	svc *Service
	pg  *store.Postgres
	now time.Time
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
	f := &fixture{t: t, ctx: ctx, pg: store.NewPostgres(pool), now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	f.svc = NewService(pool, func() time.Time { return f.now })
	return f
}

// account makes an account row directly, as sign-in would.
func (f *fixture) account(id string) string {
	f.t.Helper()
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	if err := f.pg.CreateAccount(id, pub); err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *fixture) owner(id string) string {
	f.t.Helper()
	f.account(id)
	if err := f.svc.BootstrapOwner(f.ctx, id); err != nil {
		f.t.Fatal(err)
	}
	return id
}

// check(call)(t) fails the test if call returned an error.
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

func TestBootstrapMakesTheFirstOwnerOnlyOnce(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("other")

	if err := f.svc.BootstrapOwner(f.ctx, "other"); err != nil {
		t.Fatal(err)
	}

	if f.svc.HasPlatformRole(f.ctx, "other", Owner) {
		t.Error("bootstrap gave a second owner while one exists")
	}
	if !f.svc.HasPlatformRole(f.ctx, "karim", Owner) {
		t.Error("first owner missing")
	}
}

func TestOnlyOwnersGivePlatformRoles(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	f.account("bilal")

	if err := f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy); err != nil {
		t.Fatal(err)
	}
	wantErr(t, f.svc.GrantPlatformRole(f.ctx, "sara", "bilal", Deputy), ErrForbidden)

	if !f.svc.HasPlatformRole(f.ctx, "sara", Deputy) || f.svc.HasPlatformRole(f.ctx, "bilal", Deputy) {
		t.Error("roles are not as granted")
	}
}

func TestOneAccountCanHoldSeveralRoles(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")

	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Owner))

	if !f.svc.HasPlatformRole(f.ctx, "sara", Deputy) || !f.svc.HasPlatformRole(f.ctx, "sara", Owner) {
		t.Error("sara should hold both roles")
	}
}

func TestTheLastOwnerCannotBeRemoved(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")

	wantErr(t, f.svc.RevokePlatformRole(f.ctx, "karim", "karim", Owner), ErrLastOwner)

	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Owner))
	if err := f.svc.RevokePlatformRole(f.ctx, "sara", "karim", Owner); err != nil {
		t.Fatalf("with two owners one may go: %v", err)
	}
	wantErr(t, f.svc.RevokePlatformRole(f.ctx, "sara", "sara", Owner), ErrLastOwner)
}

func TestRoleChangesAreLogged(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	noErr(t, f.svc.RevokePlatformRole(f.ctx, "karim", "sara", Deputy))

	log := check(f.svc.RoleLog(f.ctx, "karim", 10))(t)

	if len(log) < 2 || log[0].Action != "revoke deputy" || log[1].Action != "grant deputy" || log[0].ActorID != "karim" || log[0].TargetID != "sara" {
		t.Errorf("log = %+v", log)
	}
	_, err := f.svc.RoleLog(f.ctx, "sara", 10)
	wantErr(t, err, ErrForbidden)
}

func TestTopLevelGroupsNeedAPlatformRole(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("yusuf")

	g := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid An-Nur", ""))(t)
	_, err := f.svc.CreateGroup(f.ctx, "yusuf", "My group", "")

	wantErr(t, err, ErrForbidden)
	if g.ID == "" || g.Name != "Masjid An-Nur" {
		t.Errorf("group = %+v", g)
	}
}

func TestAdminsCreateSubGroupsOnlyUnderTheirOwnGroup(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("yusuf")
	f.account("aisha")
	masjid := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid An-Nur", ""))(t)
	other := check(f.svc.CreateGroup(f.ctx, "karim", "Dublin Students", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", masjid.ID, "yusuf", "Imam Yusuf", Admin))

	halaqa := check(f.svc.CreateGroup(f.ctx, "yusuf", "Brothers' halaqa", masjid.ID))(t)
	circle := check(f.svc.CreateGroup(f.ctx, "yusuf", "Youth circle A", halaqa.ID))(t)
	_, err := f.svc.CreateGroup(f.ctx, "yusuf", "Not mine", other.ID)

	wantErr(t, err, ErrForbidden)
	if circle.ParentID != halaqa.ID {
		t.Errorf("circle parent = %q, want %q", circle.ParentID, halaqa.ID)
	}
}

func TestAnAdminSeesEveryoneBelowButNotSideways(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	for _, id := range []string{"yusuf", "bilal", "hamza", "aisha", "zainab", "musa"} {
		f.account(id)
	}
	masjid := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid An-Nur", ""))(t)
	brothers := check(f.svc.CreateGroup(f.ctx, "karim", "Brothers", masjid.ID))(t)
	circle := check(f.svc.CreateGroup(f.ctx, "karim", "Youth circle A", brothers.ID))(t)
	sisters := check(f.svc.CreateGroup(f.ctx, "karim", "Sisters", masjid.ID))(t)
	add := func(g, who string, r GroupRole) {
		noErr(t, f.svc.AddMember(f.ctx, "karim", g, who, who, r))
	}
	add(masjid.ID, "yusuf", Admin)
	add(brothers.ID, "bilal", Admin)
	add(circle.ID, "hamza", Member)
	add(sisters.ID, "aisha", Admin)
	add(sisters.ID, "zainab", Member)
	add(masjid.ID, "musa", Member)

	cases := []struct {
		viewer, target string
		want           bool
	}{
		{"yusuf", "hamza", true},   // two levels down
		{"yusuf", "zainab", true},  // other branch, still below
		{"bilal", "hamza", true},   // one level down
		{"bilal", "zainab", false}, // sideways
		{"aisha", "hamza", false},  // sideways
		{"hamza", "bilal", false},  // members see nobody else
		{"hamza", "hamza", true},   // own data
		{"musa", "hamza", false},   // a plain member high up sees nobody below
		{"karim", "zainab", true},  // owner sees all
	}
	for _, c := range cases {
		if got := check(f.svc.CanViewReport(f.ctx, c.viewer, c.target))(t); got != c.want {
			t.Errorf("CanViewReport(%s, %s) = %v, want %v", c.viewer, c.target, got, c.want)
		}
	}
}

func TestMovingAGroupKeepsTheTreeRight(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("bilal")
	f.account("hamza")
	a := check(f.svc.CreateGroup(f.ctx, "karim", "A", ""))(t)
	b := check(f.svc.CreateGroup(f.ctx, "karim", "B", ""))(t)
	child := check(f.svc.CreateGroup(f.ctx, "karim", "Child", a.ID))(t)
	grand := check(f.svc.CreateGroup(f.ctx, "karim", "Grand", child.ID))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", b.ID, "bilal", "Bilal", Admin))
	noErr(t, f.svc.AddMember(f.ctx, "karim", grand.ID, "hamza", "Hamza", Member))

	if check(f.svc.CanViewReport(f.ctx, "bilal", "hamza"))(t) {
		t.Fatal("bilal sees hamza before the move")
	}
	noErr(t, f.svc.MoveGroup(f.ctx, "karim", child.ID, b.ID))

	if !check(f.svc.CanViewReport(f.ctx, "bilal", "hamza"))(t) {
		t.Error("after moving Child under B, bilal should see hamza")
	}
	wantErr(t, f.svc.MoveGroup(f.ctx, "karim", b.ID, grand.ID), ErrCycle)
}

func TestInvitesJoinMembersAndRunOut(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	f.account("omar")
	f.account("sami")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "Youth circle A", ""))(t)

	code := check(f.svc.CreateInvite(f.ctx, "karim", g.ID, 2, 24*time.Hour))(t).Code
	noErr(t, f.svc.RedeemInvite(f.ctx, "ali", code, "Ali"))
	noErr(t, f.svc.RedeemInvite(f.ctx, "omar", code, "Omar"))
	wantErr(t, f.svc.RedeemInvite(f.ctx, "sami", code, "Sami"), ErrInviteInvalid)

	if !f.svc.IsMember(f.ctx, "ali", g.ID) || f.svc.IsMember(f.ctx, "sami", g.ID) {
		t.Error("membership after invites is wrong")
	}
}

func TestInvitesExpireAndBadCodesFail(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	code := check(f.svc.CreateInvite(f.ctx, "karim", g.ID, 5, time.Hour))(t).Code

	f.now = f.now.Add(2 * time.Hour)

	wantErr(t, f.svc.RedeemInvite(f.ctx, "ali", code, "Ali"), ErrInviteInvalid)
	wantErr(t, f.svc.RedeemInvite(f.ctx, "ali", "NOPE-NOPE", "Ali"), ErrInviteInvalid)
}

func TestOnlyAdminsAboveCanInvite(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", g.ID, "ali", "Ali", Member))

	_, err := f.svc.CreateInvite(f.ctx, "ali", g.ID, 1, time.Hour)

	wantErr(t, err, ErrForbidden)
}

func TestFrozenGroupsTakeNoNewMembers(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	code := check(f.svc.CreateInvite(f.ctx, "karim", g.ID, 5, time.Hour))(t).Code

	noErr(t, f.svc.SetFrozen(f.ctx, "karim", g.ID, true))

	wantErr(t, f.svc.RedeemInvite(f.ctx, "ali", code, "Ali"), ErrFrozen)
}

func TestDeputiesCannotDisbandButOwnersCan(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	g := check(f.svc.CreateGroup(f.ctx, "sara", "G", ""))(t)
	sub := check(f.svc.CreateGroup(f.ctx, "sara", "Sub", g.ID))(t)

	wantErr(t, f.svc.DisbandGroup(f.ctx, "sara", g.ID), ErrForbidden)
	noErr(t, f.svc.DisbandGroup(f.ctx, "karim", g.ID))

	_, err := f.svc.CreateGroup(f.ctx, "karim", "Under gone", sub.ID)
	wantErr(t, err, ErrNotFound)
}

func TestDisplayNamesAreValidated(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	code := check(f.svc.CreateInvite(f.ctx, "karim", g.ID, 5, time.Hour))(t).Code

	wantErr(t, f.svc.RedeemInvite(f.ctx, "ali", code, "   "), ErrInvalid)
	_, err := f.svc.CreateGroup(f.ctx, "karim", "", "")
	wantErr(t, err, ErrInvalid)
}

func TestMyGroupsListsRoleAndNamePerGroup(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("bilal")
	a := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid An-Nur", ""))(t)
	b := check(f.svc.CreateGroup(f.ctx, "karim", "Family Rahman", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", a.ID, "bilal", "Bilal", Admin))
	noErr(t, f.svc.AddMember(f.ctx, "karim", b.ID, "bilal", "Abu Yusuf", Member))
	noErr(t, f.svc.SetFrozen(f.ctx, "karim", b.ID, true))

	got := check(f.svc.MyGroups(f.ctx, "bilal"))(t)

	if len(got) != 2 {
		t.Fatalf("got %d groups", len(got))
	}
	if got[0].Name != "Family Rahman" || got[0].Role != Member || got[0].DisplayName != "Abu Yusuf" || !got[0].Frozen {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].Name != "Masjid An-Nur" || got[1].Role != Admin || got[1].DisplayName != "Bilal" {
		t.Errorf("second = %+v", got[1])
	}
	if none := check(f.svc.MyGroups(f.ctx, "karim"))(t); len(none) != 0 {
		t.Errorf("karim belongs to no group, got %+v", none)
	}
}

func TestBadInviteRequestsAreRefused(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)

	for _, c := range []struct {
		uses int
		ttl  time.Duration
	}{{0, time.Hour}, {1001, time.Hour}, {1, 0}, {1, 31 * 24 * time.Hour}} {
		_, err := f.svc.CreateInvite(f.ctx, "karim", g.ID, c.uses, c.ttl)
		wantErr(t, err, ErrInvalid)
	}
	_, err := f.svc.CreateInvite(f.ctx, "karim", "missing", 1, time.Hour)
	wantErr(t, err, ErrNotFound)
}

func TestLeavingTheLastGroupDeletesTheAccount(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	a := check(f.svc.CreateGroup(f.ctx, "karim", "A", ""))(t)
	b := check(f.svc.CreateGroup(f.ctx, "karim", "B", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", a.ID, "ali", "Ali", Member))
	noErr(t, f.svc.AddMember(f.ctx, "karim", b.ID, "ali", "Ali", Member))

	gone := check(f.svc.LeaveGroup(f.ctx, "ali", a.ID))(t)
	if gone || !f.svc.IsMember(f.ctx, "ali", b.ID) {
		t.Fatal("leaving one of two groups must keep the account")
	}
	gone = check(f.svc.LeaveGroup(f.ctx, "ali", b.ID))(t)

	if !gone {
		t.Error("leaving the last group must delete the account")
	}
	if check(f.svc.AccountExists(f.ctx, "ali"))(t) {
		t.Error("account row still there")
	}
}

func TestPlatformStaffKeepTheirAccountWithNoGroups(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", g.ID, "karim", "Karim", Admin))

	gone := check(f.svc.LeaveGroup(f.ctx, "karim", g.ID))(t)

	if gone || !check(f.svc.AccountExists(f.ctx, "karim"))(t) {
		t.Error("an Owner leaving a group keeps the account")
	}
}

func TestLeavingAGroupYouAreNotInIsNotFound(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)

	_, err := f.svc.LeaveGroup(f.ctx, "ali", g.ID)

	wantErr(t, err, ErrNotFound)
}

func TestAdminsRemoveMembersBelowThem(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	for _, id := range []string{"yusuf", "ali", "omar"} {
		f.account(id)
	}
	top := check(f.svc.CreateGroup(f.ctx, "karim", "Top", ""))(t)
	sub := check(f.svc.CreateGroup(f.ctx, "karim", "Sub", top.ID))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", top.ID, "yusuf", "Yusuf", Admin))
	noErr(t, f.svc.AddMember(f.ctx, "karim", sub.ID, "ali", "Ali", Member))
	noErr(t, f.svc.AddMember(f.ctx, "karim", sub.ID, "omar", "Omar", Member))

	_, err := f.svc.RemoveMember(f.ctx, "omar", sub.ID, "ali")
	wantErr(t, err, ErrForbidden)
	gone := check(f.svc.RemoveMember(f.ctx, "yusuf", sub.ID, "ali"))(t)

	if !gone || f.svc.IsMember(f.ctx, "ali", sub.ID) {
		t.Error("ali should be removed, and with no group left, deleted")
	}
}

// Two Owners remove each other at the same time: one wins and the
// platform keeps exactly one Owner. (A regression guard for role changes
// under concurrency; the in-transaction Owner check also closes the gap
// where an Owner demoted between check and change could still act, which
// a test cannot force without hooks.)
func TestTwoOwnersRemovingEachOtherLeaveOneOwner(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Owner))

	for round := 0; round < 5; round++ {
		errs := make(chan error, 2)
		go func() { errs <- f.svc.RevokePlatformRole(f.ctx, "karim", "sara", Owner) }()
		go func() { errs <- f.svc.RevokePlatformRole(f.ctx, "sara", "karim", Owner) }()
		e1, e2 := <-errs, <-errs

		owners := 0
		for _, id := range []string{"karim", "sara"} {
			if f.svc.HasPlatformRole(f.ctx, id, Owner) {
				owners++
			}
		}
		if owners != 1 {
			t.Fatalf("round %d: %d owners left (errors %v, %v)", round, owners, e1, e2)
		}
		if (e1 == nil) == (e2 == nil) {
			t.Fatalf("round %d: exactly one removal should succeed, got %v and %v", round, e1, e2)
		}
		// Put the second Owner back for the next round.
		winner := "karim"
		if !f.svc.HasPlatformRole(f.ctx, "karim", Owner) {
			winner = "sara"
		}
		loser := map[string]string{"karim": "sara", "sara": "karim"}[winner]
		noErr(t, f.svc.GrantPlatformRole(f.ctx, winner, loser, Owner))
	}
}

func TestStaffListEveryGroupAndTheirRoles(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	f.account("ali")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	masjid := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid", ""))(t)
	check(f.svc.CreateGroup(f.ctx, "karim", "Circle", masjid.ID))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", masjid.ID, "ali", "Ali", Member))

	all := check(f.svc.AllGroups(f.ctx, "sara"))(t)
	if len(all) != 2 || all[0].Name != "Masjid" || all[0].Members != 1 || all[1].ParentID != masjid.ID || all[1].Members != 0 {
		t.Errorf("all groups = %+v", all)
	}
	_, err := f.svc.AllGroups(f.ctx, "ali")
	wantErr(t, err, ErrForbidden)

	if roles := f.svc.PlatformRoles(f.ctx, "karim"); len(roles) != 1 || roles[0] != Owner {
		t.Errorf("karim roles = %v", roles)
	}
	if roles := f.svc.PlatformRoles(f.ctx, "ali"); len(roles) != 0 {
		t.Errorf("ali roles = %v", roles)
	}
}

func TestStaffListWhoHoldsPlatformRoles(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	f.account("ali")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	masjid := check(f.svc.CreateGroup(f.ctx, "karim", "Masjid", ""))(t)
	noErr(t, f.svc.AddMember(f.ctx, "karim", masjid.ID, "sara", "Sara", Admin))

	holders := check(f.svc.PlatformRoleHolders(f.ctx, "sara"))(t)
	if len(holders) != 2 || holders[0].AccountID != "karim" || holders[0].Role != Owner || holders[0].DisplayName != "" ||
		holders[1].AccountID != "sara" || holders[1].Role != Deputy || holders[1].DisplayName != "Sara" || holders[1].GivenBy != "karim" {
		t.Errorf("holders = %+v", holders)
	}
	_, err := f.svc.PlatformRoleHolders(f.ctx, "ali")
	wantErr(t, err, ErrForbidden)
}
