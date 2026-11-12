-- +goose Up
-- Core schema for narfy-market (SQLite).
--
-- Money is always stored as INTEGER whole Copium. Balances are guarded by
-- CHECK constraints so a bug in the service layer can never create negative
-- money. Enums are TEXT columns with CHECK constraints.
--
-- Timestamps are UTC text ("YYYY-MM-DD HH:MM:SS.fff+00:00"), the same layout
-- the Go driver writes, so they sort and compare correctly as strings. The
-- DATETIME declared type makes the driver scan them into time.Time.

CREATE TABLE users (
    id           INTEGER PRIMARY KEY,
    discord_id   TEXT    NOT NULL UNIQUE,
    username     TEXT    NOT NULL,
    display_name TEXT    NOT NULL,
    avatar_url   TEXT,
    is_admin     BOOLEAN NOT NULL DEFAULT FALSE,
    balance      INTEGER NOT NULL DEFAULT 0 CHECK (balance >= 0),
    created_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'))
);

-- Opaque session tokens. Only the SHA-256 hash is stored so a database leak
-- does not leak usable sessions.
CREATE TABLE sessions (
    token_hash BLOB    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    expires_at DATETIME NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

CREATE TABLE markets (
    id               INTEGER PRIMARY KEY,
    kind             TEXT    NOT NULL CHECK (kind IN ('binary', 'numeric', 'choice')),
    status           TEXT    NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved', 'cancelled')),
    title            TEXT    NOT NULL CHECK (length(title) BETWEEN 3 AND 140),
    description      TEXT    NOT NULL DEFAULT '',
    -- numeric markets only: display unit ("€", "kg", ...) and the distance at
    -- which a guess earns half the payout weight of a perfect guess.
    unit             TEXT,
    tolerance        REAL    CHECK (tolerance IS NULL OR tolerance > 0),
    closes_at        DATETIME NOT NULL,
    resolved_outcome TEXT    CHECK (resolved_outcome IN ('yes', 'no')),
    resolved_value   REAL,
    -- choice markets only: the winning option (see market_options).
    resolved_option_id INTEGER REFERENCES market_options (id),
    resolution_note  TEXT,
    resolved_at      DATETIME,
    created_by       INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at       DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),

    CHECK ((kind = 'numeric') = (tolerance IS NOT NULL)),
    CHECK (kind = 'binary' OR resolved_outcome IS NULL),
    CHECK (kind = 'numeric' OR resolved_value IS NULL),
    CHECK (kind = 'choice' OR resolved_option_id IS NULL),
    CHECK (status <> 'resolved' OR resolved_outcome IS NOT NULL OR resolved_value IS NOT NULL OR resolved_option_id IS NOT NULL)
);

CREATE INDEX markets_status_closes_at_idx ON markets (status, closes_at);

-- The answers of a choice market. Fixed once the market is created, since
-- wagers point at them.
CREATE TABLE market_options (
    id        INTEGER PRIMARY KEY,
    market_id INTEGER NOT NULL REFERENCES markets (id) ON DELETE CASCADE,
    position  INTEGER NOT NULL CHECK (position >= 0),
    label     TEXT    NOT NULL CHECK (length(label) BETWEEN 1 AND 80),

    UNIQUE (market_id, position),
    UNIQUE (market_id, label)
);

-- Append-only log of every single bet. Never updated, never deleted.
CREATE TABLE wagers (
    id              INTEGER PRIMARY KEY,
    market_id       INTEGER NOT NULL REFERENCES markets (id) ON DELETE CASCADE,
    user_id         INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    side            TEXT    CHECK (side IN ('yes', 'no')),
    guess           REAL,
    option_id       INTEGER REFERENCES market_options (id),
    amount          INTEGER NOT NULL CHECK (amount > 0),
    idempotency_key TEXT    NOT NULL,
    created_at      DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),

    -- exactly one of side (binary), guess (numeric), option_id (choice)
    CHECK ((side IS NOT NULL) + (guess IS NOT NULL) + (option_id IS NOT NULL) = 1),
    UNIQUE (user_id, idempotency_key)
);

CREATE INDEX wagers_market_id_created_at_idx ON wagers (market_id, created_at, id);

-- Aggregated stake per user and outcome. For numeric markets side is NULL and
-- a user has exactly one guess which they can only top up, never change.
-- outcome folds the nullable side / option into a NOT NULL key, because
-- SQLite treats NULLs as distinct in unique constraints.
CREATE TABLE positions (
    market_id  INTEGER NOT NULL REFERENCES markets (id) ON DELETE CASCADE,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    side       TEXT    CHECK (side IN ('yes', 'no')),
    option_id  INTEGER REFERENCES market_options (id),
    outcome    TEXT    NOT NULL GENERATED ALWAYS AS (coalesce(side, 'option:' || option_id, 'guess')) STORED,
    guess      REAL,
    stake      INTEGER NOT NULL CHECK (stake > 0),
    payout     INTEGER CHECK (payout >= 0),
    created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),

    CHECK ((side IS NOT NULL) + (guess IS NOT NULL) + (option_id IS NOT NULL) = 1),
    UNIQUE (market_id, user_id, outcome)
);

CREATE INDEX positions_user_id_idx ON positions (user_id);
CREATE INDEX positions_option_id_idx ON positions (option_id);

-- Audit trail: every balance change has exactly one entry.
CREATE TABLE ledger_entries (
    id            INTEGER PRIMARY KEY,
    user_id       INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    market_id     INTEGER REFERENCES markets (id) ON DELETE SET NULL,
    wager_id      INTEGER REFERENCES wagers (id) ON DELETE SET NULL,
    delta         INTEGER NOT NULL CHECK (delta <> 0),
    reason        TEXT    NOT NULL CHECK (reason IN ('signup_bonus', 'wager', 'payout', 'refund', 'admin_grant')),
    balance_after INTEGER NOT NULL CHECK (balance_after >= 0),
    created_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'))
);

CREATE INDEX ledger_entries_user_id_idx ON ledger_entries (user_id, created_at DESC);

CREATE TABLE market_requests (
    id           INTEGER PRIMARY KEY,
    requested_by INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind         TEXT    NOT NULL CHECK (kind IN ('binary', 'numeric', 'choice')),
    title        TEXT    NOT NULL CHECK (length(title) BETWEEN 3 AND 140),
    description  TEXT    NOT NULL DEFAULT '',
    -- choice suggestions only: the proposed answers as a JSON array of strings.
    options      TEXT    CHECK (options IS NULL OR json_valid(options)),
    unit         TEXT,
    tolerance    REAL    CHECK (tolerance IS NULL OR tolerance > 0),
    closes_at    DATETIME,
    status       TEXT    NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    review_note  TEXT,
    reviewed_by  INTEGER REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at  DATETIME,
    market_id    INTEGER REFERENCES markets (id) ON DELETE SET NULL,
    created_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'))
);

CREATE INDEX market_requests_status_idx ON market_requests (status, created_at);

-- +goose Down
DROP TABLE market_requests;
DROP TABLE ledger_entries;
DROP TABLE positions;
DROP TABLE wagers;
DROP TABLE markets;
DROP TABLE market_options;
DROP TABLE sessions;
DROP TABLE users;
