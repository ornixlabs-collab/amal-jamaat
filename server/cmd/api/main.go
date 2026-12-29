// Command api runs the Amal Jamaat HTTP API.
//
// It writes no access log. Configuration comes from the environment:
//
//	DATABASE_URL      PostgreSQL. Without it a memory store is used and only
//	                  sign-in routes are served (local development only).
//	ADDR              listen address, default 127.0.0.1:8080.
//	OWNER_PUBLIC_KEY  base64 Ed25519 public key of the first Owner. Used only
//	                  while the platform has no Owner.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/api"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/groups"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/reports"
	"github.com/ornixlabs-collab/amal-jamaat/server/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler, cleanup, closeAll, err := build(ctx)
	if err != nil {
		return err
	}
	defer closeAll()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	if cleanup != nil {
		go cleanup(ctx)
	}
	fmt.Fprintln(os.Stderr, "api: listening on", addr)

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// cleanupEvery is how often ended records are deleted.
const cleanupEvery = time.Hour

func build(ctx context.Context) (http.Handler, func(context.Context), func(), error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Fprintln(os.Stderr, "api: DATABASE_URL not set, using a memory store (development only, sign-in routes only)")
		return api.NewRouter(auth.NewService(auth.NewMemoryStore(), time.Now), nil, nil), nil, func() {}, nil
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("connect: %w", err)
	}
	if err := store.Migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	pg := store.NewPostgres(pool)
	g := groups.NewService(pool, time.Now)
	if err := bootstrapOwner(ctx, pg, g); err != nil {
		pool.Close()
		return nil, nil, nil, err
	}
	authSvc := auth.NewService(pg, time.Now)
	authSvc.SetNewAccountGate(func(code string) error {
		gateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return g.AllowNewAccount(gateCtx, code)
	})
	return api.NewRouter(authSvc, g, reports.NewService(pool, g, time.Now)), func(ctx context.Context) { runCleanup(ctx, pool) }, pool.Close, nil
}

// runCleanup deletes ended records now and then every hour until ctx ends.
// It reports only counts and errors, never what the rows held.
func runCleanup(ctx context.Context, pool *pgxpool.Pool) {
	t := time.NewTicker(cleanupEvery)
	defer t.Stop()
	for {
		res, err := store.Cleanup(ctx, pool, time.Now())
		if err != nil && ctx.Err() == nil {
			fmt.Fprintln(os.Stderr, "api: cleanup:", err)
		} else if n := res.Total(); n > 0 {
			fmt.Fprintln(os.Stderr, "api: cleanup removed", n, "ended rows")
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// bootstrapOwner makes the account of OWNER_PUBLIC_KEY the first Owner,
// creating the account if that key has not signed in yet.
func bootstrapOwner(ctx context.Context, pg *store.Postgres, g *groups.Service) error {
	raw := os.Getenv("OWNER_PUBLIC_KEY")
	if raw == "" {
		return nil
	}
	pub, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("OWNER_PUBLIC_KEY must be a base64 Ed25519 public key")
	}
	id, ok, err := pg.AccountForKey(pub)
	if err != nil {
		return err
	}
	if !ok {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return err
		}
		id = hex.EncodeToString(b)
		if err := pg.CreateAccount(id, pub); err != nil {
			return err
		}
	}
	return g.BootstrapOwner(ctx, id)
}
