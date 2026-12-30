//go:build e2e

// Package e2e drives a running server end to end over HTTPS, the way the
// phone does. Run against a live stack (see deploy/e2e.sh):
//
//	E2E_BASE_URL=https://localhost:18443 E2E_CA_FILE=root.crt \
//	E2E_OWNER_WORDS="twelve words ..." go test -tags e2e ./e2e/
package e2e

import (
	"bytes"
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/phrase"
)

type client struct {
	t    *testing.T
	base string
	http *http.Client
}

type reply struct {
	status int
	header http.Header
	data   map[string]any
	code   string
}

func newClient(t *testing.T) *client {
	base := os.Getenv("E2E_BASE_URL")
	if base == "" {
		t.Skip("E2E_BASE_URL not set")
	}
	pool := x509.NewCertPool()
	if f := os.Getenv("E2E_CA_FILE"); f != "" {
		pem, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		pool.AppendCertsFromPEM(pem)
	}
	return &client{t: t, base: strings.TrimRight(base, "/"), http: &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}},
	}}
}

func (c *client) call(method, path, token string, body any) reply {
	c.t.Helper()
	var buf io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		buf = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "amal-muhasabah")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var env struct {
		Data  map[string]any `json:"data"`
		Error *struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = json.Unmarshal(raw, &env)
	r := reply{status: resp.StatusCode, header: resp.Header, data: env.Data}
	if env.Error != nil {
		r.code = env.Error.Code
	}
	return r
}

func (c *client) ok(method, path, token string, body any) map[string]any {
	c.t.Helper()
	r := c.call(method, path, token, body)
	if r.status != http.StatusOK {
		c.t.Fatalf("%s %s: %d %s", method, path, r.status, r.code)
	}
	return r.data
}

// signIn signs a challenge with the key, as the phone does.
func (c *client) signIn(priv ed25519.PrivateKey, invite string) reply {
	c.t.Helper()
	ch := c.ok("POST", "/v1/auth/challenge", "", nil)
	nonce, _ := base64.StdEncoding.DecodeString(ch["nonce"].(string))
	sig := ed25519.Sign(priv, append([]byte("amal-jamaat-auth-v1:"), nonce...))
	return c.call("POST", "/v1/auth/sign-in", "", map[string]any{
		"public_key":   base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey)),
		"challenge_id": ch["id"], "signature": base64.StdEncoding.EncodeToString(sig), "invite_code": invite,
	})
}

func ownerKey(t *testing.T) ed25519.PrivateKey {
	words := strings.Fields(os.Getenv("E2E_OWNER_WORDS"))
	if len(words) != 12 {
		t.Skip("E2E_OWNER_WORDS not set")
	}
	seed, err := phrase.Seed(words)
	if err != nil {
		t.Fatal(err)
	}
	return ed25519.NewKeyFromSeed(seed[:32])
}

func freshKey(t *testing.T) ed25519.PrivateKey {
	words, _, err := phrase.New()
	if err != nil {
		t.Fatal(err)
	}
	seed, _ := phrase.Seed(words)
	return ed25519.NewKeyFromSeed(seed[:32])
}

func TestHealthAndHeaders(t *testing.T) {
	c := newClient(t)
	h := c.call("GET", "/healthz", "", nil)
	if h.status != http.StatusOK || h.data["version"] == "" {
		t.Fatalf("healthz = %d %+v", h.status, h.data)
	}
	if r := c.call("GET", "/readyz", "", nil); r.status != http.StatusOK {
		t.Fatalf("readyz = %d", r.status)
	}
	if h.header.Get("Server") != "" {
		t.Errorf("Server header leaks: %q", h.header.Get("Server"))
	}
	if !strings.Contains(h.header.Get("Strict-Transport-Security"), "max-age") {
		t.Error("no HSTS")
	}
	if h.header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", h.header.Get("Cache-Control"))
	}
}

func TestTheWholeJourney(t *testing.T) {
	c := newClient(t)
	owner := c.signIn(ownerKey(t), "")
	if owner.status != http.StatusOK {
		t.Fatalf("owner sign-in = %d %s (is OWNER_PUBLIC_KEY set to these words?)", owner.status, owner.code)
	}
	ot := owner.data["token"].(string)
	if roles := c.ok("GET", "/v1/me", ot, nil)["platform_roles"].([]any); len(roles) == 0 || roles[0] != "owner" {
		t.Fatalf("owner roles = %v", roles)
	}

	// The Owner opens a group with a standard amal, and an invite.
	g := c.ok("POST", "/v1/groups", ot, map[string]any{"name": "E2E Masjid " + time.Now().Format("150405")})
	gid := g["id"].(string)
	item := c.ok("POST", "/v1/groups/"+gid+"/items", ot, map[string]any{
		"name": "Fajr in jamaat", "kind": "check", "target": 1, "schedule": "daily", "required": true, "key": "fajr", "category": "fard_salah",
	})
	inv := c.ok("POST", "/v1/groups/"+gid+"/invites", ot, map[string]any{"uses": 2, "ttl_hours": 24})

	// Invite only: a new key without a code gets nowhere.
	member := freshKey(t)
	if r := c.signIn(member, ""); r.status != http.StatusForbidden || r.code != "invite_required" {
		t.Fatalf("sign-in without invite = %d %s", r.status, r.code)
	}
	m := c.signIn(member, strings.ToLower(inv["code"].(string)))
	if m.status != http.StatusOK {
		t.Fatalf("member sign-in = %d %s", m.status, m.code)
	}
	mt, mid := m.data["token"].(string), m.data["account_id"].(string)
	c.ok("POST", "/v1/invites/redeem", mt, map[string]any{"code": inv["code"], "display_name": "Ali"})
	if groups := c.ok("GET", "/v1/me/groups", mt, nil)["groups"].([]any); len(groups) != 1 {
		t.Fatalf("member groups = %v", groups)
	}

	// The phone pulls the list and pushes a tick.
	changes := c.ok("GET", "/v1/sync/changes", mt, nil)["items"].([]any)
	if len(changes) != 1 || changes[0].(map[string]any)["key"] != "fajr" {
		t.Fatalf("changes = %v", changes)
	}
	today := time.Now().UTC().Format("2006-01-02")
	res := c.ok("POST", "/v1/sync/logs", mt, map[string]any{"logs": []map[string]any{{
		"item_id": item["id"], "day": today, "done": true, "count": 1, "jamaat": true,
		"changed_at": time.Now().UTC().Add(-time.Minute).Format(time.RFC3339),
	}}})
	if res["accepted"] != float64(1) {
		t.Fatalf("push = %v", res)
	}

	// The Owner reads the reports; the member sees who looked.
	rep := c.ok("GET", "/v1/groups/"+gid+"/report?from="+today+"&to="+today, ot, nil)
	if rep["score"].(map[string]any)["done"] != float64(1) {
		t.Errorf("group report = %v", rep)
	}
	day := c.ok("GET", "/v1/reports/"+mid+"/"+today, ot, nil)
	if day["score"].(map[string]any)["done"] != float64(1) {
		t.Errorf("day report = %v", day)
	}
	views := c.ok("GET", "/v1/me/views", mt, nil)["views"].([]any)
	if len(views) != 1 || views[0].(map[string]any)["viewer_role"] != "owner" {
		t.Errorf("views = %v", views)
	}

	// A member may not read the Owner's day, nor the platform's groups.
	if r := c.call("GET", "/v1/groups", mt, nil); r.status != http.StatusForbidden {
		t.Errorf("member listed every group: %d", r.status)
	}

	// Leaving the last group deletes the account; its token stops working.
	left := c.ok("POST", "/v1/groups/"+gid+"/leave", mt, nil)
	if left["account_deleted"] != true {
		t.Errorf("leave = %v", left)
	}
	if r := c.call("GET", "/v1/me", mt, nil); r.status != http.StatusUnauthorized {
		t.Errorf("deleted account still signed in: %d", r.status)
	}

	// Clean up the test group.
	c.ok("DELETE", "/v1/groups/"+gid, ot, nil)
}
