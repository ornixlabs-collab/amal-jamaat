// Package auth signs members in with a key pair made on their device. The
// server never learns who a member is: it keeps a public key under a random
// account id, single-use challenges, and hashes of short-lived tokens.
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

const (
	// ChallengeTTL is how long a challenge can be signed.
	ChallengeTTL = 2 * time.Minute
	// TokenTTL is how long a sign-in lasts before the app signs a new challenge.
	TokenTTL = 24 * time.Hour

	nonceSize = 32
	tokenSize = 32
	idSize    = 16
	// messagePrefix separates our signatures from anything else the key signs.
	messagePrefix = "amal-jamaat-auth-v1:"
)

var (
	ErrUnknownChallenge = errors.New("auth: challenge unknown, used or expired")
	ErrBadSignature     = errors.New("auth: signature does not match")
	ErrBadKey           = errors.New("auth: public key is malformed")
	ErrBadToken         = errors.New("auth: token unknown or expired")
)

// Challenge is a random nonce the device signs to prove it holds the key.
type Challenge struct {
	ID    string
	Nonce []byte
}

// Session is the result of a sign-in. Token is shown once; only its hash is
// stored.
type Session struct {
	AccountID string
	Token     string
	ExpiresAt time.Time
}

// Store keeps challenges, accounts and token hashes.
type Store interface {
	PutChallenge(id string, nonce []byte, expires time.Time) error
	// TakeChallenge removes the challenge and returns it, so it works once.
	TakeChallenge(id string) (nonce []byte, expires time.Time, ok bool, err error)
	AccountForKey(pub ed25519.PublicKey) (accountID string, ok bool, err error)
	CreateAccount(accountID string, pub ed25519.PublicKey) error
	PutToken(hash string, accountID string, expires time.Time) error
	TokenAccount(hash string) (accountID string, expires time.Time, ok bool, err error)
	DeleteAccount(accountID string) error
}

// Service signs members in.
type Service struct {
	store Store
	now   func() time.Time
	gate  func(inviteCode string) error
}

// SetNewAccountGate decides whether a key never seen before may get an
// account, given the invite code sent with its sign-in. Without a gate
// every new key gets one. Existing accounts never pass through it.
func (s *Service) SetNewAccountGate(gate func(inviteCode string) error) {
	s.gate = gate
}

// NewService builds a Service. now is the clock, so tests can move time.
func NewService(store Store, now func() time.Time) *Service {
	return &Service{store: store, now: now}
}

// SignedMessage is what the device signs for a challenge nonce.
func SignedMessage(nonce []byte) []byte {
	return append([]byte(messagePrefix), nonce...)
}

func randomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	return b, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewChallenge makes a single-use challenge that expires after ChallengeTTL.
func (s *Service) NewChallenge() (Challenge, error) {
	id, err := randomBytes(idSize)
	if err != nil {
		return Challenge{}, err
	}
	nonce, err := randomBytes(nonceSize)
	if err != nil {
		return Challenge{}, err
	}
	ch := Challenge{ID: hex.EncodeToString(id), Nonce: nonce}
	if err := s.store.PutChallenge(ch.ID, nonce, s.now().Add(ChallengeTTL)); err != nil {
		return Challenge{}, err
	}
	return ch, nil
}

// SignIn checks the signature over the challenge and returns a session. A
// new key gets a new random account. The challenge is used up either way.
func (s *Service) SignIn(pub ed25519.PublicKey, challengeID string, sig []byte) (Session, error) {
	return s.SignInWithInvite(pub, challengeID, sig, "")
}

// SignInWithInvite is SignIn with an invite code, which the new account
// gate may ask for before a new key gets an account.
func (s *Service) SignInWithInvite(pub ed25519.PublicKey, challengeID string, sig []byte, inviteCode string) (Session, error) {
	nonce, expires, ok, err := s.store.TakeChallenge(challengeID)
	if err != nil {
		return Session{}, err
	}
	if !ok || s.now().After(expires) {
		return Session{}, ErrUnknownChallenge
	}
	if len(pub) != ed25519.PublicKeySize {
		return Session{}, ErrBadKey
	}
	if len(sig) != ed25519.SignatureSize || !ed25519.Verify(pub, SignedMessage(nonce), sig) {
		return Session{}, ErrBadSignature
	}

	accountID, err := s.accountFor(pub, inviteCode)
	if err != nil {
		return Session{}, err
	}
	raw, err := randomBytes(tokenSize)
	if err != nil {
		return Session{}, err
	}
	sess := Session{
		AccountID: accountID,
		Token:     base64.RawURLEncoding.EncodeToString(raw),
		ExpiresAt: s.now().Add(TokenTTL),
	}
	if err := s.store.PutToken(hashToken(sess.Token), accountID, sess.ExpiresAt); err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *Service) accountFor(pub ed25519.PublicKey, inviteCode string) (string, error) {
	id, ok, err := s.store.AccountForKey(pub)
	if err != nil || ok {
		return id, err
	}
	if s.gate != nil {
		if err := s.gate(inviteCode); err != nil {
			return "", err
		}
	}
	raw, err := randomBytes(idSize)
	if err != nil {
		return "", err
	}
	id = hex.EncodeToString(raw)
	return id, s.store.CreateAccount(id, pub)
}

// Authenticate returns the account a token belongs to.
func (s *Service) Authenticate(token string) (string, error) {
	accountID, expires, ok, err := s.store.TokenAccount(hashToken(token))
	if err != nil {
		return "", err
	}
	if !ok || s.now().After(expires) {
		return "", ErrBadToken
	}
	return accountID, nil
}

// DeleteAccount removes the account, its key and all its tokens.
func (s *Service) DeleteAccount(accountID string) error {
	return s.store.DeleteAccount(accountID)
}
