package auth

import (
	"crypto/ed25519"
	"sync"
	"time"
)

type challenge struct {
	nonce   []byte
	expires time.Time
}

type token struct {
	accountID string
	expires   time.Time
}

// MemoryStore keeps everything in memory. It backs the tests and a
// single-process development server; production uses PostgreSQL.
type MemoryStore struct {
	mu         sync.Mutex
	challenges map[string]challenge
	keys       map[string]string // public key -> account id
	tokens     map[string]token  // token hash -> token
}

// NewMemoryStore returns an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		challenges: map[string]challenge{},
		keys:       map[string]string{},
		tokens:     map[string]token{},
	}
}

func (m *MemoryStore) PutChallenge(id string, nonce []byte, expires time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.challenges[id] = challenge{nonce: nonce, expires: expires}
	return nil
}

func (m *MemoryStore) TakeChallenge(id string) ([]byte, time.Time, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.challenges[id]
	delete(m.challenges, id)
	return c.nonce, c.expires, ok, nil
}

func (m *MemoryStore) AccountForKey(pub ed25519.PublicKey) (string, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.keys[string(pub)]
	return id, ok, nil
}

func (m *MemoryStore) CreateAccount(accountID string, pub ed25519.PublicKey) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.keys[string(pub)] = accountID
	return nil
}

func (m *MemoryStore) PutToken(hash, accountID string, expires time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tokens[hash] = token{accountID: accountID, expires: expires}
	return nil
}

func (m *MemoryStore) TokenAccount(hash string) (string, time.Time, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tokens[hash]
	return t.accountID, t.expires, ok, nil
}

func (m *MemoryStore) DeleteAccount(accountID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, id := range m.keys {
		if id == accountID {
			delete(m.keys, k)
		}
	}
	for h, t := range m.tokens {
		if t.accountID == accountID {
			delete(m.tokens, h)
		}
	}
	return nil
}

// hasRawToken reports whether a raw token is stored as a key (it must not be).
func (m *MemoryStore) hasRawToken(raw string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.tokens[raw]
	return ok
}
