package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ornixlabs-collab/amal-jamaat/server/internal/auth"
)

// The same contract runs against the memory store and PostgreSQL, so the
// development store and production behave alike.
func stores(t *testing.T) map[string]auth.Store {
	t.Helper()
	out := map[string]auth.Store{"memory": auth.NewMemoryStore()}
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Log("TEST_DATABASE_URL not set: PostgreSQL store skipped")
		return out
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
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatalf("second migrate must be a no-op: %v", err)
	}
	out["postgres"] = NewPostgres(pool)
	return out
}

func newPub(t *testing.T) ed25519.PublicKey {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub
}

func TestStoreContract(t *testing.T) {
	at := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	for name, s := range stores(t) {
		t.Run(name, func(t *testing.T) {
			t.Run("a challenge is taken once", func(t *testing.T) {
				if err := s.PutChallenge("c1", []byte("nonce"), at); err != nil {
					t.Fatal(err)
				}
				nonce, exp, ok, err := s.TakeChallenge("c1")
				if err != nil || !ok || string(nonce) != "nonce" || !exp.Equal(at) {
					t.Fatalf("first take = %q %v %v %v", nonce, exp, ok, err)
				}
				if _, _, ok, _ := s.TakeChallenge("c1"); ok {
					t.Error("second take found the challenge")
				}
			})

			t.Run("an account is found by its key", func(t *testing.T) {
				pub := newPub(t)
				if _, ok, _ := s.AccountForKey(pub); ok {
					t.Fatal("found an account before creating it")
				}
				if err := s.CreateAccount("acct-"+name, pub); err != nil {
					t.Fatal(err)
				}
				id, ok, err := s.AccountForKey(pub)
				if err != nil || !ok || id != "acct-"+name {
					t.Errorf("AccountForKey = %q %v %v", id, ok, err)
				}
			})

			t.Run("tokens resolve and die with their account", func(t *testing.T) {
				pub := newPub(t)
				id := "acct2-" + name
				if err := s.CreateAccount(id, pub); err != nil {
					t.Fatal(err)
				}
				if err := s.PutToken("hash-"+name, id, at); err != nil {
					t.Fatal(err)
				}
				got, exp, ok, err := s.TokenAccount("hash-" + name)
				if err != nil || !ok || got != id || !exp.Equal(at) {
					t.Fatalf("TokenAccount = %q %v %v %v", got, exp, ok, err)
				}
				if err := s.DeleteAccount(id); err != nil {
					t.Fatal(err)
				}
				if _, _, ok, _ := s.TokenAccount("hash-" + name); ok {
					t.Error("token outlived its account")
				}
				if _, ok, _ := s.AccountForKey(pub); ok {
					t.Error("key outlived its account")
				}
			})

			t.Run("a missing token is not an error", func(t *testing.T) {
				if _, _, ok, err := s.TokenAccount("none"); ok || err != nil {
					t.Errorf("got ok=%v err=%v", ok, err)
				}
			})
		})
	}
}

func TestPostgresRejectsADuplicateKey(t *testing.T) {
	s, ok := stores(t)["postgres"]
	if !ok {
		t.Skip("TEST_DATABASE_URL not set")
	}
	pub := newPub(t)
	if err := s.CreateAccount("dup-a", pub); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateAccount("dup-b", pub); err == nil {
		t.Error("a second account with the same key was accepted")
	}
}
