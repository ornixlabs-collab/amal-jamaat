-- An amal item belongs either to a group (its list, set by admins) or to
-- one account (a member's own item). Only own items marked shared ever
-- reach the server; private ones stay on the phone.
CREATE TABLE amal_items (
    id         text PRIMARY KEY CHECK (char_length(id) BETWEEN 8 AND 64),
    group_id   text REFERENCES groups (id) ON DELETE CASCADE,
    account_id text REFERENCES accounts (id) ON DELETE CASCADE,
    name       text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    kind       text NOT NULL CHECK (kind IN ('check', 'counter')),
    target     int  NOT NULL DEFAULT 1 CHECK (target BETWEEN 1 AND 100000),
    schedule   text NOT NULL CHECK (schedule IN ('daily', 'weekly', 'days')),
    days       int[] NOT NULL DEFAULT '{}',
    required   boolean NOT NULL DEFAULT false,
    deleted    boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((group_id IS NULL) <> (account_id IS NULL))
);
CREATE INDEX amal_items_group ON amal_items (group_id);
CREATE INDEX amal_items_account ON amal_items (account_id);

-- The full day report: one row per account, item and day. changed_at is
-- when the phone made the change; the newer change wins.
CREATE TABLE daily_logs (
    account_id text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    item_id    text NOT NULL REFERENCES amal_items (id) ON DELETE CASCADE,
    day        date NOT NULL,
    done       boolean NOT NULL DEFAULT false,
    count      int     NOT NULL DEFAULT 0 CHECK (count BETWEEN 0 AND 1000000),
    jamaat     boolean NOT NULL DEFAULT false,
    changed_at timestamptz NOT NULL,
    PRIMARY KEY (account_id, item_id, day)
);
CREATE INDEX daily_logs_account_day ON daily_logs (account_id, day);

-- Who opened whose report, so members can see it.
CREATE TABLE report_views (
    id        bigserial PRIMARY KEY,
    viewer_id text REFERENCES accounts (id) ON DELETE SET NULL,
    target_id text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    day       date NOT NULL,
    viewed_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX report_views_target ON report_views (target_id, viewed_at DESC);
