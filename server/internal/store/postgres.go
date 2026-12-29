package store

import (
	"context"
	"crypto/ed25519"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// queryTimeout bounds each call, since auth.Store carries no context yet.
const queryTimeout = 5 * time.Second

// Postgres implements auth.Store.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres wraps a pool. Run Migrate first.
func NewPostgres(pool *pgxpool.Pool) *Postgres {
	return &Postgres{pool: pool}
}

func (p *Postgres) ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), queryTimeout)
}

func (p *Postgres) PutChallenge(id string, nonce []byte, expires time.Time) error {
	ctx, cancel := p.ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO auth_challenges (id, nonce, expires_at) VALUES ($1, $2, $3)`, id, nonce, expires)
	return err
}

func (p *Postgres) TakeChallenge(id string) ([]byte, time.Time, bool, error) {
	ctx, cancel := p.ctx()
	defer cancel()
	var nonce []byte
	var expires time.Time
	err := p.pool.QueryRow(ctx, `DELETE FROM auth_challenges WHERE id = $1 RETURNING nonce, expires_at`, id).Scan(&nonce, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, time.Time{}, false, nil
	}
	return nonce, expires.UTC(), err == nil, err
}

func (p *Postgres) AccountForKey(pub ed25519.PublicKey) (string, bool, error) {
	ctx, cancel := p.ctx()
	defer cancel()
	var id string
	err := p.pool.QueryRow(ctx, `SELECT id FROM accounts WHERE public_key = $1`, []byte(pub)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

func (p *Postgres) CreateAccount(accountID string, pub ed25519.PublicKey) error {
	ctx, cancel := p.ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO accounts (id, public_key) VALUES ($1, $2)`, accountID, []byte(pub))
	return err
}

func (p *Postgres) PutToken(hash, accountID string, expires time.Time) error {
	ctx, cancel := p.ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO auth_tokens (hash, account_id, expires_at) VALUES ($1, $2, $3)`, hash, accountID, expires)
	return err
}

func (p *Postgres) TokenAccount(hash string) (string, time.Time, bool, error) {
	ctx, cancel := p.ctx()
	defer cancel()
	var id string
	var expires time.Time
	err := p.pool.QueryRow(ctx, `SELECT account_id, expires_at FROM auth_tokens WHERE hash = $1`, hash).Scan(&id, &expires)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", time.Time{}, false, nil
	}
	return id, expires.UTC(), err == nil, err
}

// DeleteAccount removes the account; its tokens go with it (ON DELETE CASCADE).
func (p *Postgres) DeleteAccount(accountID string) error {
	ctx, cancel := p.ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `DELETE FROM accounts WHERE id = $1`, accountID)
	return err
}
