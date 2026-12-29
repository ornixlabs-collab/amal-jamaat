-- Platform roles: any number of accounts per role, several roles per account.
CREATE TABLE platform_roles (
    account_id text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    role       text NOT NULL CHECK (role IN ('owner', 'deputy')),
    given_by   text REFERENCES accounts (id) ON DELETE SET NULL,
    given_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, role)
);

-- Who gave or removed which role, or changed which setting. Actors are
-- kept by id only; a deleted account leaves NULL behind.
CREATE TABLE role_log (
    id         bigserial PRIMARY KEY,
    actor_id   text REFERENCES accounts (id) ON DELETE SET NULL,
    target_id  text REFERENCES accounts (id) ON DELETE SET NULL,
    action     text NOT NULL,
    detail     text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE groups (
    id         text PRIMARY KEY,
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    parent_id  text REFERENCES groups (id) ON DELETE CASCADE,
    frozen     boolean NOT NULL DEFAULT false,
    created_by text REFERENCES accounts (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Closure table: one row per ancestor/descendant pair, including each
-- group with itself at depth 0. "Everything under X" is one lookup.
CREATE TABLE group_paths (
    ancestor_id   text NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    descendant_id text NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    depth         int  NOT NULL CHECK (depth >= 0),
    PRIMARY KEY (ancestor_id, descendant_id)
);
CREATE INDEX group_paths_descendant ON group_paths (descendant_id);

CREATE TABLE memberships (
    account_id   text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    group_id     text NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    role         text NOT NULL CHECK (role IN ('member', 'admin')),
    display_name text NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 40),
    joined_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, group_id)
);
CREATE INDEX memberships_group ON memberships (group_id);

-- Invite codes are stored only as SHA-256 hashes.
CREATE TABLE invites (
    code_hash  text PRIMARY KEY,
    group_id   text NOT NULL REFERENCES groups (id) ON DELETE CASCADE,
    created_by text REFERENCES accounts (id) ON DELETE SET NULL,
    uses_left  int  NOT NULL CHECK (uses_left >= 0),
    expires_at timestamptz NOT NULL
);
CREATE INDEX invites_group ON invites (group_id);
