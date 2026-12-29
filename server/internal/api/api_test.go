package api

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/ratelimit"
)

type testServer struct {
	t       *testing.T
	handler http.Handler
	now     time.Time
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	ts := &testServer{t: t, now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	svc := auth.NewService(auth.NewMemoryStore(), func() time.Time { return ts.now })
	ts.handler = NewRouter(svc, nil, nil)
	return ts
}

func (ts *testServer) do(method, path, token string, body any) (int, envelope) {
	ts.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			ts.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	ts.handler.ServeHTTP(rec, req)
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		ts.t.Fatalf("%s %s: body is not an envelope: %q", method, path, rec.Body.String())
	}
	return rec.Code, env
}

func (ts *testServer) signIn(pub ed25519.PublicKey, priv ed25519.PrivateKey) map[string]any {
	ts.t.Helper()
	code, env := ts.do("POST", "/v1/auth/challenge", "", nil)
	if code != http.StatusOK {
		ts.t.Fatalf("challenge: %d %+v", code, env)
	}
	ch := env.Data.(map[string]any)
	nonce, _ := base64.StdEncoding.DecodeString(ch["nonce"].(string))
	code, env = ts.do("POST", "/v1/auth/sign-in", "", map[string]string{
		"public_key":   base64.StdEncoding.EncodeToString(pub),
		"challenge_id": ch["id"].(string),
		"signature":    base64.StdEncoding.EncodeToString(ed25519.Sign(priv, auth.SignedMessage(nonce))),
	})
	if code != http.StatusOK {
		ts.t.Fatalf("sign-in: %d %+v", code, env)
	}
	return env.Data.(map[string]any)
}

func key(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSignInThenMeReturnsTheAccount(t *testing.T) {
	ts := newTestServer(t)
	pub, priv := key(t)

	sess := ts.signIn(pub, priv)
	code, env := ts.do("GET", "/v1/me", sess["token"].(string), nil)

	if code != http.StatusOK {
		t.Fatalf("me: %d %+v", code, env)
	}
	if got := env.Data.(map[string]any)["account_id"]; got != sess["account_id"] {
		t.Errorf("me account_id = %v, want %v", got, sess["account_id"])
	}
}

func TestMeWithoutATokenIs401(t *testing.T) {
	ts := newTestServer(t)

	code, env := ts.do("GET", "/v1/me", "", nil)

	if code != http.StatusUnauthorized || env.Error == nil || env.Error.Code != "unauthorized" {
		t.Errorf("got %d %+v, want 401 unauthorized", code, env)
	}
}

func TestSignInWithAWrongSignatureIs401(t *testing.T) {
	ts := newTestServer(t)
	pub, _ := key(t)
	_, otherPriv := key(t)
	_, env := ts.do("POST", "/v1/auth/challenge", "", nil)
	ch := env.Data.(map[string]any)
	nonce, _ := base64.StdEncoding.DecodeString(ch["nonce"].(string))

	code, env := ts.do("POST", "/v1/auth/sign-in", "", map[string]string{
		"public_key":   base64.StdEncoding.EncodeToString(pub),
		"challenge_id": ch["id"].(string),
		"signature":    base64.StdEncoding.EncodeToString(ed25519.Sign(otherPriv, auth.SignedMessage(nonce))),
	})

	if code != http.StatusUnauthorized || env.Error.Code != "bad_signature" {
		t.Errorf("got %d %+v, want 401 bad_signature", code, env)
	}
}

func TestSignInRejectsBadInput(t *testing.T) {
	ts := newTestServer(t)
	cases := map[string]any{
		"not base64":     map[string]string{"public_key": "%%%", "challenge_id": "x", "signature": "AA=="},
		"missing fields": map[string]string{},
		"wrong key size": map[string]string{"public_key": "AAAA", "challenge_id": "x", "signature": "AA=="},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			code, env := ts.do("POST", "/v1/auth/sign-in", "", body)
			if code != http.StatusBadRequest || env.Error == nil {
				t.Errorf("got %d %+v, want 400", code, env)
			}
		})
	}
}

func TestDeletingTheAccountEndsTheToken(t *testing.T) {
	ts := newTestServer(t)
	pub, priv := key(t)
	sess := ts.signIn(pub, priv)
	token := sess["token"].(string)

	code, _ := ts.do("DELETE", "/v1/account", token, nil)
	if code != http.StatusOK {
		t.Fatalf("delete: %d", code)
	}

	if code, _ := ts.do("GET", "/v1/me", token, nil); code != http.StatusUnauthorized {
		t.Errorf("me after delete = %d, want 401", code)
	}
}

func TestOversizedBodiesAreRefused(t *testing.T) {
	ts := newTestServer(t)
	req := httptest.NewRequest("POST", "/v1/auth/sign-in", strings.NewReader(`{"public_key":"`+strings.Repeat("A", 2*maxBodyBytes)+`"}`))
	rec := httptest.NewRecorder()

	ts.handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("got %d, want 400 or 413", rec.Code)
	}
}

func TestResponsesCarryNoStoreAndSecurityHeaders(t *testing.T) {
	ts := newTestServer(t)
	req := httptest.NewRequest("POST", "/v1/auth/challenge", nil)
	rec := httptest.NewRecorder()

	ts.handler.ServeHTTP(rec, req)

	for h, want := range map[string]string{
		"Cache-Control":          "no-store",
		"X-Content-Type-Options": "nosniff",
		"Content-Type":           "application/json",
	} {
		if got := rec.Header().Get(h); !strings.HasPrefix(got, want) {
			t.Errorf("%s = %q, want %q", h, got, want)
		}
	}
}

func TestUnknownRoutesUseTheEnvelope(t *testing.T) {
	ts := newTestServer(t)

	code, env := ts.do("GET", "/v1/nope", "", nil)

	if code != http.StatusNotFound || env.Error == nil || env.Error.Code != "not_found" {
		t.Errorf("got %d %+v, want 404 not_found", code, env)
	}
}

func TestRateLimitsAnswer429WithRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	svc := auth.NewService(auth.NewMemoryStore(), clock)
	h := NewRouterWithLimits(svc, nil, nil, Limits{
		Auth:       ratelimit.New(2, time.Minute, clock),
		PerAccount: ratelimit.New(1, time.Minute, clock),
	})
	ts := &testServer{t: t, handler: h, now: now}

	ts.do("POST", "/v1/auth/challenge", "", nil)
	ts.do("POST", "/v1/auth/challenge", "", nil)
	req := httptest.NewRequest("POST", "/v1/auth/challenge", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("third challenge = %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	var env envelope
	_ = json.Unmarshal(rec.Body.Bytes(), &env)
	if env.Error == nil || env.Error.Code != "rate_limited" {
		t.Errorf("body = %s", rec.Body.String())
	}
}

func TestSignedInRequestsAreLimitedPerAccount(t *testing.T) {
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	svc := auth.NewService(auth.NewMemoryStore(), clock)
	ts := &testServer{t: t, now: now}
	ts.handler = NewRouterWithLimits(svc, nil, nil, Limits{
		Auth:       ratelimit.New(100, time.Minute, clock),
		PerAccount: ratelimit.New(2, time.Minute, clock),
	})
	pubA, privA := key(t)
	pubB, privB := key(t)
	a := ts.signIn(pubA, privA)["token"].(string)
	b := ts.signIn(pubB, privB)["token"].(string)

	ts.do("GET", "/v1/me", a, nil)
	ts.do("GET", "/v1/me", a, nil)
	codeA, _ := ts.do("GET", "/v1/me", a, nil)
	codeB, _ := ts.do("GET", "/v1/me", b, nil)

	if codeA != http.StatusTooManyRequests || codeB != http.StatusOK {
		t.Errorf("a third = %d (want 429), b first = %d (want 200)", codeA, codeB)
	}
}
