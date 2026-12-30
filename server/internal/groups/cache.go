package groups

import (
	"context"
	"sync"
	"time"
)

// cacheTTL bounds how long a cached setting or role is trusted. Changes
// made through this server clear the cache at once; the TTL only matters
// for changes made straight in the database.
const cacheTTL = 30 * time.Second

// maxCachedAccounts caps the role cache; past it the cache starts over.
const maxCachedAccounts = 10000

// cache keeps the server settings and each account's platform roles in
// memory, so the access checks on every request do not each query them.
type cache struct {
	mu        sync.Mutex
	settings  *Settings
	settingAt time.Time
	roles     map[string]cachedRoles
}

type cachedRoles struct {
	owner, deputy bool
	at            time.Time
}

func newCache() *cache {
	return &cache{roles: make(map[string]cachedRoles)}
}

func (c *cache) getSettings(now time.Time) (Settings, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.settings == nil || now.Sub(c.settingAt) >= cacheTTL {
		return Settings{}, false
	}
	return *c.settings, true
}

func (c *cache) putSettings(st Settings, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings, c.settingAt = &st, now
}

func (c *cache) getRoles(accountID string, now time.Time) (cachedRoles, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.roles[accountID]
	if !ok || now.Sub(r.at) >= cacheTTL {
		return cachedRoles{}, false
	}
	return r, true
}

func (c *cache) putRoles(accountID string, r cachedRoles) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.roles) >= maxCachedAccounts {
		c.roles = make(map[string]cachedRoles)
	}
	c.roles[accountID] = r
}

// forget clears everything: after any settings or role change.
func (c *cache) forget() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings = nil
	c.roles = make(map[string]cachedRoles)
}

// ForgetCaches drops the cached settings and roles, for a change made
// straight in the database (tests, a manual fix).
func (s *Service) ForgetCaches() { s.cache.forget() }

// rolesOf returns an account's platform roles, from the cache when fresh.
// A failed query counts as no role and is not cached.
func (s *Service) rolesOf(ctx context.Context, accountID string) cachedRoles {
	now := time.Now()
	if r, ok := s.cache.getRoles(accountID, now); ok {
		return r
	}
	rows, err := s.pool.Query(ctx, `SELECT role FROM platform_roles WHERE account_id = $1`, accountID)
	if err != nil {
		return cachedRoles{}
	}
	defer rows.Close()
	r := cachedRoles{at: now}
	for rows.Next() {
		var role string
		if rows.Scan(&role) != nil {
			return cachedRoles{}
		}
		r.owner = r.owner || role == string(Owner)
		r.deputy = r.deputy || role == string(Deputy)
	}
	if rows.Err() != nil {
		return cachedRoles{}
	}
	s.cache.putRoles(accountID, r)
	return r
}
