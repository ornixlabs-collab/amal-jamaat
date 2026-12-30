package groups

import (
	"testing"
	"time"
)

func TestSettingsStartAtSafeDefaults(t *testing.T) {
	f := setup(t)

	got := check(f.svc.Settings(f.ctx))(t)

	want := Settings{SignupMode: SignupInvite, TopLevelCreators: CreatorsStaff, ReminderLimit: 1, ReportKeepDays: 730,
		DeputyEveryday: true, DeputyGroups: true, DeputyAdmins: true}
	if got != want {
		t.Errorf("defaults = %+v", got)
	}
}

func TestDeputiesChangeEverydaySettingsButNotTheirOwnPowers(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	f.account("ali")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	s := check(f.svc.Settings(f.ctx))(t)

	s.SignupMode = SignupPublic
	noErr(t, f.svc.UpdateSettings(f.ctx, "sara", s))
	s.DeputyAdmins = false
	wantErr(t, f.svc.UpdateSettings(f.ctx, "sara", s), ErrForbidden)
	wantErr(t, f.svc.UpdateSettings(f.ctx, "ali", check(f.svc.Settings(f.ctx))(t)), ErrForbidden)

	if got := check(f.svc.Settings(f.ctx))(t); got.SignupMode != SignupPublic || !got.DeputyAdmins {
		t.Errorf("settings = %+v", got)
	}
}

func TestSettingsAreValidatedAndLogged(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	s := check(f.svc.Settings(f.ctx))(t)

	bad := s
	bad.SignupMode = "open"
	wantErr(t, f.svc.UpdateSettings(f.ctx, "karim", bad), ErrInvalid)
	bad = s
	bad.ReportKeepDays = 10
	wantErr(t, f.svc.UpdateSettings(f.ctx, "karim", bad), ErrInvalid)

	s.ReminderLimit = 2
	s.TopLevelCreators = CreatorsOwners
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))

	log := check(f.svc.RoleLog(f.ctx, "karim", 5))(t)
	if log[0].Action != "settings" || log[0].Detail != "reminder_limit=2 top_level_creators=owners" {
		t.Errorf("log = %+v", log[0])
	}
}

func TestTopLevelCreatorsOwnersStopsDeputies(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	s := check(f.svc.Settings(f.ctx))(t)
	s.TopLevelCreators = CreatorsOwners
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))

	_, err := f.svc.CreateGroup(f.ctx, "sara", "G", "")

	wantErr(t, err, ErrForbidden)
	check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
}

func TestDeputySwitchesLimitWhatDeputiesDo(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")
	f.account("ali")
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	s := check(f.svc.Settings(f.ctx))(t)

	s.DeputyAdmins = false
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))
	wantErr(t, f.svc.AddMember(f.ctx, "sara", g.ID, "ali", "Ali", Admin), ErrForbidden)
	noErr(t, f.svc.AddMember(f.ctx, "sara", g.ID, "ali", "Ali", Member))

	s.DeputyGroups = false
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))
	wantErr(t, f.svc.SetFrozen(f.ctx, "sara", g.ID, true), ErrForbidden)
	_, err := f.svc.CreateGroup(f.ctx, "sara", "Sub", g.ID)
	wantErr(t, err, ErrForbidden)

	s.DeputyEveryday = false
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))
	wantErr(t, f.svc.UpdateSettings(f.ctx, "sara", s), ErrForbidden)

	if !check(f.svc.CanViewReport(f.ctx, "sara", "ali"))(t) {
		t.Error("deputies always see reports")
	}
}

func TestNoticesShowUntilTheirEnd(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("ali")

	n := check(f.svc.CreateNotice(f.ctx, "karim", "Ramadan timetable", "It is in the app", f.now.Add(48*time.Hour)))(t)
	_, err := f.svc.CreateNotice(f.ctx, "ali", "Spam", "", f.now.Add(time.Hour))
	wantErr(t, err, ErrForbidden)
	_, err = f.svc.CreateNotice(f.ctx, "karim", "", "", f.now.Add(time.Hour))
	wantErr(t, err, ErrInvalid)
	_, err = f.svc.CreateNotice(f.ctx, "karim", "Old", "", f.now.Add(-time.Hour))
	wantErr(t, err, ErrInvalid)

	if live := check(f.svc.ActiveNotices(f.ctx))(t); len(live) != 1 || live[0].Title != "Ramadan timetable" {
		t.Errorf("live = %+v", live)
	}
	f.now = f.now.Add(72 * time.Hour)
	if live := check(f.svc.ActiveNotices(f.ctx))(t); len(live) != 0 {
		t.Errorf("ended notice still live: %+v", live)
	}
	wantErr(t, f.svc.DeleteNotice(f.ctx, "ali", n.ID), ErrForbidden)
	noErr(t, f.svc.DeleteNotice(f.ctx, "karim", n.ID))
}

func TestSignupGateFollowsTheMode(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	g := check(f.svc.CreateGroup(f.ctx, "karim", "G", ""))(t)
	inv := check(f.svc.CreateInvite(f.ctx, "karim", g.ID, 1, time.Hour))(t)

	wantErr(t, f.svc.AllowNewAccount(f.ctx, ""), ErrInviteRequired)
	wantErr(t, f.svc.AllowNewAccount(f.ctx, "AAAAA-BBBBB"), ErrInviteRequired)
	noErr(t, f.svc.AllowNewAccount(f.ctx, inv.Code))

	s := check(f.svc.Settings(f.ctx))(t)
	s.SignupMode = SignupPublic
	noErr(t, f.svc.UpdateSettings(f.ctx, "karim", s))
	noErr(t, f.svc.AllowNewAccount(f.ctx, ""))
}

func TestSettingsAndRolesAreCachedUntilChanged(t *testing.T) {
	f := setup(t)
	f.owner("karim")
	f.account("sara")

	if _, err := f.svc.Settings(f.ctx); err != nil {
		t.Fatal(err)
	}
	// A change straight in the database is not seen while cached...
	if _, err := f.svc.pool.Exec(f.ctx, `UPDATE server_settings SET signup_mode = 'public'`); err != nil {
		t.Fatal(err)
	}
	if st, _ := f.svc.Settings(f.ctx); st.SignupMode != SignupInvite {
		t.Errorf("signup = %s, want the cached invite", st.SignupMode)
	}
	// ...but a change through the service clears the cache at once.
	if f.svc.HasPlatformRole(f.ctx, "sara", Deputy) {
		t.Fatal("sara is no deputy yet")
	}
	noErr(t, f.svc.GrantPlatformRole(f.ctx, "karim", "sara", Deputy))
	if !f.svc.HasPlatformRole(f.ctx, "sara", Deputy) {
		t.Error("a granted role must show at once")
	}
	if st, _ := f.svc.Settings(f.ctx); st.SignupMode != SignupPublic {
		t.Errorf("signup = %s, want public after the cache was cleared", st.SignupMode)
	}
	noErr(t, f.svc.RevokePlatformRole(f.ctx, "karim", "sara", Deputy))
	if f.svc.HasPlatformRole(f.ctx, "sara", Deputy) {
		t.Error("a revoked role must go at once")
	}
}
