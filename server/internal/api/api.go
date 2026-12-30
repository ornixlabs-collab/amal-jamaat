// Package api serves the HTTP API. It logs no request: no IP address, no
// path, no user agent ever reaches a log or the database.
package api

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/ratelimit"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/reports"
)

const maxBodyBytes = 16 << 10

// envelope is the shape of every response.
type envelope struct {
	Data  any       `json:"data"`
	Error *apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ctxKey struct{}

// Limits are the in-memory rate limiters: one shared by the sign-in
// routes (there is no IP to tell callers apart, by design) and one per
// signed-in account.
type Limits struct {
	Auth       *ratelimit.Limiter
	PerAccount *ratelimit.Limiter
}

// Options are the router's production extras: the database ping for
// /readyz and the version /healthz reports.
type Options struct {
	Ping    Pinger
	Version string
}

// requestDeadline bounds each request's work, below the server's write timeout.
const requestDeadline = 10 * time.Second

const (
	authPerMinute    = 600
	accountPerMinute = 300
)

// NewRouter wires the API routes with the default limits. With nil groups
// and reports services only the sign-in routes are served.
func NewRouter(svc *auth.Service, g *groups.Service, rep *reports.Service) http.Handler {
	return NewRouterWithLimits(svc, g, rep, Limits{
		Auth:       ratelimit.New(authPerMinute, time.Minute, time.Now),
		PerAccount: ratelimit.New(accountPerMinute, time.Minute, time.Now),
	})
}

// NewRouterWithLimits is NewRouter with chosen limits.
func NewRouterWithLimits(svc *auth.Service, g *groups.Service, rep *reports.Service, lim Limits) http.Handler {
	return NewRouterWith(svc, g, rep, lim, Options{Version: "dev"})
}

// NewProductionRouter is NewRouter with the health checks wired to the database.
func NewProductionRouter(svc *auth.Service, g *groups.Service, rep *reports.Service, opt Options) http.Handler {
	return NewRouterWith(svc, g, rep, Limits{
		Auth:       ratelimit.New(authPerMinute, time.Minute, time.Now),
		PerAccount: ratelimit.New(accountPerMinute, time.Minute, time.Now),
	}, opt)
}

// NewRouterWith wires every route with chosen limits and options.
func NewRouterWith(svc *auth.Service, g *groups.Service, rep *reports.Service, lim Limits, opt Options) http.Handler {
	h := &handlers{auth: svc, groups: g, reports: rep}
	r := chi.NewRouter()
	r.Use(recoverPanics, securityHeaders, limitBody, requestTimeout(requestDeadline))
	healthRoutes(r, opt.Ping, opt.Version)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such route")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
	})

	r.Route("/v1", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(limitBy(lim.Auth, func(*http.Request) string { return "auth" }))
			r.Post("/auth/challenge", h.challenge)
			r.Post("/auth/sign-in", h.signIn)
		})
		r.Group(func(r chi.Router) {
			r.Use(h.requireAccount, limitBy(lim.PerAccount, accountFrom))
			r.Get("/me", h.me)
			r.Delete("/account", h.deleteAccount)
			if g != nil {
				h.groupRoutes(r)
			}
			if rep != nil {
				h.reportRoutes(r)
			}
		})
	})
	return r
}

type handlers struct {
	auth    *auth.Service
	groups  *groups.Service
	reports *reports.Service
}

func (h *handlers) challenge(w http.ResponseWriter, _ *http.Request) {
	ch, err := h.auth.NewChallenge()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not make a challenge")
		return
	}
	writeData(w, map[string]any{
		"id":         ch.ID,
		"nonce":      base64.StdEncoding.EncodeToString(ch.Nonce),
		"expires_in": int(auth.ChallengeTTL / time.Second),
	})
}

type signInRequest struct {
	PublicKey   string `json:"public_key"`
	ChallengeID string `json:"challenge_id"`
	Signature   string `json:"signature"`
	InviteCode  string `json:"invite_code"`
}

func (h *handlers) signIn(w http.ResponseWriter, r *http.Request) {
	var req signInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "body must be JSON")
		return
	}
	pub, errPub := base64.StdEncoding.DecodeString(req.PublicKey)
	sig, errSig := base64.StdEncoding.DecodeString(req.Signature)
	if errPub != nil || errSig != nil || req.ChallengeID == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "public_key, challenge_id and signature are required, keys in base64")
		return
	}
	if len(pub) != ed25519.PublicKeySize {
		writeError(w, http.StatusBadRequest, "bad_key", "public key must be 32 bytes")
		return
	}

	sess, err := h.auth.SignInWithInvite(pub, req.ChallengeID, sig, req.InviteCode)
	switch {
	case errors.Is(err, groups.ErrInviteRequired):
		writeError(w, http.StatusForbidden, "invite_required", "sign-up needs a valid invite code")
	case errors.Is(err, auth.ErrUnknownChallenge):
		writeError(w, http.StatusUnauthorized, "bad_challenge", "challenge unknown, used or expired")
	case errors.Is(err, auth.ErrBadSignature):
		writeError(w, http.StatusUnauthorized, "bad_signature", "signature does not match")
	case errors.Is(err, auth.ErrBadKey):
		writeError(w, http.StatusBadRequest, "bad_key", "public key is malformed")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "could not sign in")
	default:
		writeData(w, map[string]any{
			"account_id": sess.AccountID,
			"token":      sess.Token,
			"expires_at": sess.ExpiresAt.UTC().Format(time.RFC3339),
		})
	}
}

func (h *handlers) requireAccount(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "sign in first")
			return
		}
		accountID, err := h.auth.Authenticate(token)
		if errors.Is(err, auth.ErrBadToken) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "token unknown or expired")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "could not check the token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, accountID)))
	})
}

func accountFrom(r *http.Request) string {
	id, _ := r.Context().Value(ctxKey{}).(string)
	return id
}

func (h *handlers) me(w http.ResponseWriter, r *http.Request) {
	roles := []string{}
	if h.groups != nil {
		for _, role := range h.groups.PlatformRoles(r.Context(), accountFrom(r)) {
			roles = append(roles, string(role))
		}
	}
	writeData(w, map[string]any{"account_id": accountFrom(r), "platform_roles": roles})
}

func (h *handlers) deleteAccount(w http.ResponseWriter, r *http.Request) {
	if err := h.auth.DeleteAccount(accountFrom(r)); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not delete the account")
		return
	}
	writeData(w, map[string]any{"deleted": true})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// limitBy refuses a request once its key is over the limit for the window.
func limitBy(l *ratelimit.Limiter, key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ok, retry := l.Allow(key(r)); !ok {
				w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
				writeError(w, http.StatusTooManyRequests, "rate_limited", "too many requests, try again shortly")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func limitBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

func writeData(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, envelope{Data: data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, envelope{Error: &apiError{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, body envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
