package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/ratelimit"
)

func healthServer(t *testing.T, ping Pinger) *testServer {
	ts := &testServer{t: t, now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	svc := auth.NewService(auth.NewMemoryStore(), func() time.Time { return ts.now })
	ts.handler = NewRouterWith(svc, nil, nil, Limits{
		Auth:       ratelimit.New(1, time.Minute, time.Now),
		PerAccount: ratelimit.New(1, time.Minute, time.Now),
	}, Options{Ping: ping, Version: "1.2.3"})
	return ts
}

func TestHealthAndReadiness(t *testing.T) {
	ts := healthServer(t, func(context.Context) error { return nil })
	code, env := ts.do("GET", "/healthz", "", nil)
	if code != http.StatusOK || env.Data.(map[string]any)["version"] != "1.2.3" {
		t.Errorf("healthz = %d %+v", code, env)
	}
	for i := 0; i < 3; i++ { // never rate limited
		if code, _ := ts.do("GET", "/readyz", "", nil); code != http.StatusOK {
			t.Fatalf("readyz = %d", code)
		}
	}
}

func TestNotReadyWhenTheDatabaseIsDown(t *testing.T) {
	ts := healthServer(t, func(context.Context) error { return errors.New("down") })
	code, env := ts.do("GET", "/readyz", "", nil)
	if code != http.StatusServiceUnavailable || env.Error.Code != "not_ready" {
		t.Errorf("readyz = %d %+v", code, env.Error)
	}
}

func TestAPanicBecomesA500(t *testing.T) {
	h := recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/v1/me", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("code = %d", rec.Code)
	}
}

func TestEachRequestHasADeadline(t *testing.T) {
	var deadline time.Time
	var ok bool
	h := requestTimeout(time.Second)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		deadline, ok = r.Context().Deadline()
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if !ok || time.Until(deadline) > time.Second {
		t.Errorf("deadline = %v %v", deadline, ok)
	}
}
