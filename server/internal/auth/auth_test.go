package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"testing"
	"time"
)

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func newTestService(t *testing.T) (*Service, *clock) {
	t.Helper()
	c := &clock{now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	return NewService(NewMemoryStore(), c.Now), c
}

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func signIn(t *testing.T, s *Service, pub ed25519.PublicKey, priv ed25519.PrivateKey) (string, Session) {
	t.Helper()
	ch, err := s.NewChallenge()
	if err != nil {
		t.Fatal(err)
	}
	sess, err := s.SignIn(pub, ch.ID, ed25519.Sign(priv, SignedMessage(ch.Nonce)))
	if err != nil {
		t.Fatalf("SignIn: %v", err)
	}
	return ch.ID, sess
}

func TestSignInWithAValidSignatureGivesATokenThatResolvesToTheAccount(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)

	_, sess := signIn(t, s, pub, priv)

	acct, err := s.Authenticate(sess.Token)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if acct != sess.AccountID || acct == "" {
		t.Errorf("Authenticate = %q, want %q", acct, sess.AccountID)
	}
}

func TestTheSameKeyAlwaysGetsTheSameAccount(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)

	_, first := signIn(t, s, pub, priv)
	_, second := signIn(t, s, pub, priv)

	if first.AccountID != second.AccountID {
		t.Errorf("account changed between sign-ins: %q then %q", first.AccountID, second.AccountID)
	}
	if first.Token == second.Token {
		t.Error("two sign-ins returned the same token")
	}
}

func TestTheAccountIDDoesNotRevealThePublicKey(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)

	_, sess := signIn(t, s, pub, priv)

	if len(sess.AccountID) == 0 || string(pub) == sess.AccountID {
		t.Errorf("account id %q should be random, not the key", sess.AccountID)
	}
}

func TestSignInRejectsAWrongSignature(t *testing.T) {
	s, _ := newTestService(t)
	pub, _ := newKey(t)
	_, otherPriv := newKey(t)
	ch, _ := s.NewChallenge()

	_, err := s.SignIn(pub, ch.ID, ed25519.Sign(otherPriv, SignedMessage(ch.Nonce)))

	if !errors.Is(err, ErrBadSignature) {
		t.Errorf("err = %v, want ErrBadSignature", err)
	}
}

func TestSignInRejectsASignatureOverTheBareNonce(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)
	ch, _ := s.NewChallenge()

	_, err := s.SignIn(pub, ch.ID, ed25519.Sign(priv, ch.Nonce))

	if !errors.Is(err, ErrBadSignature) {
		t.Errorf("err = %v, want ErrBadSignature (message must carry the domain prefix)", err)
	}
}

func TestAChallengeWorksOnlyOnce(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)
	ch, _ := s.NewChallenge()
	sig := ed25519.Sign(priv, SignedMessage(ch.Nonce))

	if _, err := s.SignIn(pub, ch.ID, sig); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignIn(pub, ch.ID, sig); !errors.Is(err, ErrUnknownChallenge) {
		t.Errorf("replay err = %v, want ErrUnknownChallenge", err)
	}
}

func TestAnExpiredChallengeIsRejected(t *testing.T) {
	s, c := newTestService(t)
	pub, priv := newKey(t)
	ch, _ := s.NewChallenge()
	c.now = c.now.Add(ChallengeTTL + time.Second)

	_, err := s.SignIn(pub, ch.ID, ed25519.Sign(priv, SignedMessage(ch.Nonce)))

	if !errors.Is(err, ErrUnknownChallenge) {
		t.Errorf("err = %v, want ErrUnknownChallenge", err)
	}
}

func TestAFailedSignInStillUsesUpTheChallenge(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)
	ch, _ := s.NewChallenge()

	_, _ = s.SignIn(pub, ch.ID, make([]byte, ed25519.SignatureSize))
	_, err := s.SignIn(pub, ch.ID, ed25519.Sign(priv, SignedMessage(ch.Nonce)))

	if !errors.Is(err, ErrUnknownChallenge) {
		t.Errorf("err = %v, want ErrUnknownChallenge", err)
	}
}

func TestSignInRejectsMalformedKeysAndSignatures(t *testing.T) {
	s, _ := newTestService(t)
	ch, _ := s.NewChallenge()
	if _, err := s.SignIn([]byte("short"), ch.ID, make([]byte, ed25519.SignatureSize)); !errors.Is(err, ErrBadKey) {
		t.Errorf("short key err = %v, want ErrBadKey", err)
	}
	pub, _ := newKey(t)
	ch2, _ := s.NewChallenge()
	if _, err := s.SignIn(pub, ch2.ID, []byte("short")); !errors.Is(err, ErrBadSignature) {
		t.Errorf("short signature err = %v, want ErrBadSignature", err)
	}
}

func TestATokenExpires(t *testing.T) {
	s, c := newTestService(t)
	pub, priv := newKey(t)
	_, sess := signIn(t, s, pub, priv)

	c.now = c.now.Add(TokenTTL + time.Second)

	if _, err := s.Authenticate(sess.Token); !errors.Is(err, ErrBadToken) {
		t.Errorf("err = %v, want ErrBadToken", err)
	}
}

func TestAnUnknownTokenIsRejected(t *testing.T) {
	s, _ := newTestService(t)

	if _, err := s.Authenticate("not-a-token"); !errors.Is(err, ErrBadToken) {
		t.Errorf("err = %v, want ErrBadToken", err)
	}
}

func TestDeletingAnAccountEndsItsTokens(t *testing.T) {
	s, _ := newTestService(t)
	pub, priv := newKey(t)
	_, sess := signIn(t, s, pub, priv)

	if err := s.DeleteAccount(sess.AccountID); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Authenticate(sess.Token); !errors.Is(err, ErrBadToken) {
		t.Errorf("err = %v, want ErrBadToken after delete", err)
	}
	_, again := signIn(t, s, pub, priv)
	if again.AccountID == sess.AccountID {
		t.Error("a deleted account came back with the same id")
	}
}

func TestTheStoreNeverHoldsTheRawToken(t *testing.T) {
	store := NewMemoryStore()
	c := &clock{now: time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)}
	s := NewService(store, c.Now)
	pub, priv := newKey(t)

	_, sess := signIn(t, s, pub, priv)

	if store.hasRawToken(sess.Token) {
		t.Error("store keeps the raw token; it should keep only a hash")
	}
}

func TestTheNewAccountGateDecidesForNewKeysOnly(t *testing.T) {
	s, _ := newTestService(t)
	gateErr := errors.New("closed")
	var seen []string
	s.SetNewAccountGate(func(invite string) error {
		seen = append(seen, invite)
		if invite == "GOOD" {
			return nil
		}
		return gateErr
	})
	pub, priv := newKey(t)

	ch, _ := s.NewChallenge()
	if _, err := s.SignInWithInvite(pub, ch.ID, ed25519.Sign(priv, SignedMessage(ch.Nonce)), "BAD"); !errors.Is(err, gateErr) {
		t.Fatalf("bad invite err = %v", err)
	}
	ch, _ = s.NewChallenge()
	if _, err := s.SignInWithInvite(pub, ch.ID, ed25519.Sign(priv, SignedMessage(ch.Nonce)), "GOOD"); err != nil {
		t.Fatal(err)
	}
	signIn(t, s, pub, priv) // existing key: no invite needed

	if len(seen) != 2 {
		t.Errorf("gate asked %d times, want 2 (never for an existing key)", len(seen))
	}
}
