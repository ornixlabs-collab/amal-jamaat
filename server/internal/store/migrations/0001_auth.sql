-- Accounts hold a public key under a random id, and nothing else about a person.
CREATE TABLE accounts (
    id         text PRIMARY KEY,
    public_key bytea NOT NULL UNIQUE CHECK (octet_length(public_key) = 32),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Single-use sign-in challenges. Taken (deleted) on first use.
CREATE TABLE auth_challenges (
    id         text PRIMARY KEY,
    nonce      bytea NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_challenges_expires_at ON auth_challenges (expires_at);

-- Only the SHA-256 hash of each token is stored.
CREATE TABLE auth_tokens (
    hash       text PRIMARY KEY,
    account_id text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
CREATE INDEX auth_tokens_account_id ON auth_tokens (account_id);
CREATE INDEX auth_tokens_expires_at ON auth_tokens (expires_at);
