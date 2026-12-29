package api

import (
	"context"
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
	ts.handler = NewRouter(auth.NewService(store.NewPostgres(pool), clock), g, reports.NewService(pool, g, clock))
	return &pgServer{testServer: ts, groups: g}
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
