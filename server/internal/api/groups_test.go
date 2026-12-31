package api

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/reports"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/store"
)

type pgServer struct {
	*testServer
	groups *groups.Service
}

func newPGServer(t *testing.T) *pgServer {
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
	ts := &testServer{t: t, now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return ts.now }
	g := groups.NewService(pool, clock)
	authSvc := auth.NewService(store.NewPostgres(pool), clock)
	ts.handler = NewRouter(authSvc, g, reports.NewService(pool, g, clock))
	ps := &pgServer{testServer: ts, groups: g}
	// Public sign-up, so tests can make accounts freely; one test turns it off.
	if _, err := pool.Exec(ctx, `UPDATE server_settings SET signup_mode = 'public'`); err != nil {
		t.Fatal(err)
	}
	authSvc.SetNewAccountGate(func(code string) error { return g.AllowNewAccount(context.Background(), code) })
	return ps
}

type user struct {
	id, token string
}

func (s *pgServer) user() user {
	pub, priv := key(s.t)
	sess := s.signIn(pub, priv)
	return user{id: sess["account_id"].(string), token: sess["token"].(string)}
}

func (s *pgServer) owner() user {
	u := s.user()
	if err := s.groups.BootstrapOwner(context.Background(), u.id); err != nil {
		s.t.Fatal(err)
	}
	return u
}

func (s *pgServer) ok(method, path string, u user, body any) map[string]any {
	s.t.Helper()
	code, env := s.do(method, path, u.token, body)
	if code != http.StatusOK {
		s.t.Fatalf("%s %s: %d %+v", method, path, code, env.Error)
	}
	m, _ := env.Data.(map[string]any)
	return m
}

func (s *pgServer) fails(method, path string, u user, body any, status int, code string) {
	s.t.Helper()
	got, env := s.do(method, path, u.token, body)
	if got != status || env.Error == nil || env.Error.Code != code {
		s.t.Fatalf("%s %s: got %d %+v, want %d %s", method, path, got, env.Error, status, code)
	}
}

func TestGroupFlowOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, yusuf, ali := s.owner(), s.user(), s.user()

	masjid := s.ok("POST", "/v1/groups", karim, map[string]any{"name": "Masjid An-Nur"})
	gid := masjid["id"].(string)
	s.ok("PUT", "/v1/groups/"+gid+"/members/"+yusuf.id, karim, map[string]any{"display_name": "Imam Yusuf", "role": "admin"})
	sub := s.ok("POST", "/v1/groups", yusuf, map[string]any{"name": "Brothers' halaqa", "parent_id": gid})
	inv := s.ok("POST", "/v1/groups/"+sub["id"].(string)+"/invites", yusuf, map[string]any{"uses": 1, "ttl_hours": 48})
	s.ok("POST", "/v1/invites/redeem", ali, map[string]any{"code": inv["code"], "display_name": "Ali"})

	mine := s.ok("GET", "/v1/me/groups", ali, nil)
	list := mine["groups"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["name"] != "Brothers' halaqa" || list[0].(map[string]any)["role"] != "member" {
		t.Errorf("ali's groups = %+v", list)
	}
	if exp := inv["expires_at"].(string); exp != "2026-12-31T10:00:00Z" {
		t.Errorf("expires_at = %s", exp)
	}
}

func TestGroupRoutesMapErrors(t *testing.T) {
	s := newPGServer(t)
	karim, nobody := s.owner(), s.user()
	g := s.ok("POST", "/v1/groups", karim, map[string]any{"name": "G"})
	gid := g["id"].(string)

	s.fails("POST", "/v1/groups", nobody, map[string]any{"name": "Mine"}, http.StatusForbidden, "forbidden")
	s.fails("POST", "/v1/groups", karim, map[string]any{"name": ""}, http.StatusBadRequest, "invalid")
	s.fails("POST", "/v1/groups", karim, map[string]any{"name": "X", "parent_id": "missing"}, http.StatusNotFound, "not_found")
	s.fails("POST", "/v1/groups/"+gid+"/move", karim, map[string]any{"parent_id": gid}, http.StatusConflict, "cycle")
	s.fails("POST", "/v1/invites/redeem", nobody, map[string]any{"code": "AAAAA-BBBBB", "display_name": "N"}, http.StatusNotFound, "invite_invalid")
	s.fails("DELETE", "/v1/platform-roles/"+karim.id+"/owner", karim, nil, http.StatusConflict, "last_owner")
	s.fails("PUT", "/v1/platform-roles/"+nobody.id+"/king", karim, nil, http.StatusBadRequest, "invalid")
	s.fails("POST", "/v1/groups", karim, "not an object", http.StatusBadRequest, "bad_request")
}

func TestFreezeAndDisbandOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, sara, ali := s.owner(), s.user(), s.user()
	s.ok("PUT", "/v1/platform-roles/"+sara.id+"/deputy", karim, nil)
	g := s.ok("POST", "/v1/groups", sara, map[string]any{"name": "G"})
	gid := g["id"].(string)
	inv := s.ok("POST", "/v1/groups/"+gid+"/invites", sara, map[string]any{"uses": 3, "ttl_hours": 1})

	s.ok("POST", "/v1/groups/"+gid+"/freeze", sara, map[string]any{"frozen": true})
	s.fails("POST", "/v1/invites/redeem", ali, map[string]any{"code": inv["code"], "display_name": "Ali"}, http.StatusConflict, "frozen")
	s.fails("DELETE", "/v1/groups/"+gid, sara, nil, http.StatusForbidden, "forbidden")
	s.ok("DELETE", "/v1/groups/"+gid, karim, nil)
	s.fails("DELETE", "/v1/groups/"+gid, karim, nil, http.StatusNotFound, "not_found")
}

func TestRoleLogOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, sara := s.owner(), s.user()
	s.ok("PUT", "/v1/platform-roles/"+sara.id+"/deputy", karim, nil)
	s.ok("DELETE", "/v1/platform-roles/"+sara.id+"/deputy", karim, nil)

	log := s.ok("GET", "/v1/role-log?limit=5", karim, nil)["entries"].([]any)

	if len(log) != 3 || log[0].(map[string]any)["action"] != "revoke deputy" {
		t.Errorf("log = %+v", log)
	}
	s.fails("GET", "/v1/role-log", sara, nil, http.StatusForbidden, "forbidden")
}

func TestGroupRoutesNeedSignIn(t *testing.T) {
	s := newPGServer(t)

	s.fails("POST", "/v1/groups", user{}, map[string]any{"name": "G"}, http.StatusUnauthorized, "unauthorized")
}

func TestInviteOnlySignUpOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim := s.owner()
	st := s.ok("GET", "/v1/settings", karim, nil)
	st["signup_mode"] = "invite"
	s.ok("PUT", "/v1/settings", karim, st)
	g := s.ok("POST", "/v1/groups", karim, map[string]any{"name": "G"})["id"].(string)
	code := s.ok("POST", "/v1/groups/"+g+"/invites", karim, map[string]any{"uses": 1, "ttl_hours": 1})["code"].(string)

	pub, priv := key(t)
	try := func(invite string) (int, envelope) {
		_, env := s.do("POST", "/v1/auth/challenge", "", nil)
		ch := env.Data.(map[string]any)
		nonce, _ := base64.StdEncoding.DecodeString(ch["nonce"].(string))
		return s.do("POST", "/v1/auth/sign-in", "", map[string]string{
			"public_key":   base64.StdEncoding.EncodeToString(pub),
			"challenge_id": ch["id"].(string),
			"signature":    base64.StdEncoding.EncodeToString(ed25519.Sign(priv, auth.SignedMessage(nonce))),
			"invite_code":  invite,
		})
	}

	if code, env := try(""); code != http.StatusForbidden || env.Error.Code != "invite_required" {
		t.Fatalf("no invite: %d %+v", code, env.Error)
	}
	if got, env := try(code); got != http.StatusOK {
		t.Fatalf("with invite: %d %+v", got, env.Error)
	}
	if got, _ := try(""); got != http.StatusOK {
		t.Errorf("an existing account signs in without an invite, got %d", got)
	}
}

func TestSettingsAndNoticesOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, ali := s.owner(), s.user()

	s.fails("GET", "/v1/settings", ali, nil, http.StatusForbidden, "forbidden")
	st := s.ok("GET", "/v1/settings", karim, nil)
	st["reminder_limit"] = 99
	s.fails("PUT", "/v1/settings", karim, st, http.StatusBadRequest, "invalid")

	n := s.ok("POST", "/v1/notices", karim, map[string]any{"title": "Ramadan timetable", "until": s.now.Add(24 * time.Hour).Format(time.RFC3339)})
	list := s.ok("GET", "/v1/notices", ali, nil)["notices"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["title"] != "Ramadan timetable" {
		t.Errorf("notices = %+v", list)
	}
	s.fails("POST", "/v1/notices", ali, map[string]any{"title": "x", "until": s.now.Add(time.Hour).Format(time.RFC3339)}, http.StatusForbidden, "forbidden")
	s.ok("DELETE", "/v1/notices/"+n["id"].(string), karim, nil)
}

func TestStaffSeeEveryGroupAndTheirRolesOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, ali := s.owner(), s.user()
	s.ok("POST", "/v1/groups", karim, map[string]any{"name": "Masjid"})

	all := s.ok("GET", "/v1/groups", karim, nil)["groups"].([]any)
	if len(all) != 1 || all[0].(map[string]any)["members"] != float64(0) {
		t.Errorf("groups = %+v", all)
	}
	s.fails("GET", "/v1/groups", ali, nil, http.StatusForbidden, "forbidden")

	roles := s.ok("GET", "/v1/me", karim, nil)["platform_roles"].([]any)
	if len(roles) != 1 || roles[0] != "owner" {
		t.Errorf("karim roles = %v", roles)
	}
	if roles := s.ok("GET", "/v1/me", ali, nil)["platform_roles"].([]any); len(roles) != 0 {
		t.Errorf("ali roles = %v", roles)
	}
}

func TestStaffListPlatformRoleHoldersOverHTTP(t *testing.T) {
	s := newPGServer(t)
	karim, ali := s.owner(), s.user()

	holders := s.ok("GET", "/v1/platform-roles", karim, nil)["holders"].([]any)
	if len(holders) != 1 || holders[0].(map[string]any)["role"] != "owner" || holders[0].(map[string]any)["account_id"] != karim.id {
		t.Errorf("holders = %+v", holders)
	}
	s.fails("GET", "/v1/platform-roles", ali, nil, http.StatusForbidden, "forbidden")
}
