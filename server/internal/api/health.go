package api

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"time"
)

// Pinger reports whether the database answers; nil means no database.
type Pinger func(context.Context) error

// healthRoutes: /healthz says the process runs, /readyz that it can serve
// (the database answers). Neither needs a token or counts toward limits.
func healthRoutes(r interface {
	Get(string, http.HandlerFunc)
}, ping Pinger, version string) {
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeData(w, map[string]any{"ok": true, "version": version})
	})
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if ping != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := ping(ctx); err != nil {
				writeError(w, http.StatusServiceUnavailable, "not_ready", "the database does not answer")
				return
			}
		}
		writeData(w, map[string]any{"ok": true})
	})
}

// recoverPanics turns a panic into a 500 and logs only the panic and its
// stack, never the request.
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				fmt.Fprintf(os.Stderr, "api: panic: %v\n%s", v, debug.Stack())
				writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// requestTimeout ends each request's database work after d.
func requestTimeout(d time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), d)
			defer cancel()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
