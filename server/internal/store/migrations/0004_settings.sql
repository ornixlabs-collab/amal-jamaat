-- The ecosystem's settings: exactly one row.
CREATE TABLE server_settings (
    id                   int PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    signup_mode          text NOT NULL DEFAULT 'invite' CHECK (signup_mode IN ('invite', 'public')),
    top_level_creators   text NOT NULL DEFAULT 'staff' CHECK (top_level_creators IN ('staff', 'owners')),
    reminder_limit       int  NOT NULL DEFAULT 1 CHECK (reminder_limit BETWEEN 0 AND 10),
    report_keep_days     int  NOT NULL DEFAULT 730 CHECK (report_keep_days = 0 OR report_keep_days BETWEEN 30 AND 3650),
    deputy_everyday      boolean NOT NULL DEFAULT true,
    deputy_groups        boolean NOT NULL DEFAULT true,
    deputy_admins        boolean NOT NULL DEFAULT true
);
INSERT INTO server_settings (id) VALUES (1);

-- App-wide notices shown in the Jamaat tab.
CREATE TABLE notices (
    id         text PRIMARY KEY,
    title      text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 80),
    body       text NOT NULL DEFAULT '' CHECK (char_length(body) <= 500),
    until      timestamptz NOT NULL,
    created_by text REFERENCES accounts (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notices_until ON notices (until);
