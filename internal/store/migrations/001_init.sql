CREATE TABLE IF NOT EXISTS players (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL UNIQUE,
    token      TEXT        NOT NULL UNIQUE,
    rating     INTEGER     NOT NULL DEFAULT 1000,
    wins       INTEGER     NOT NULL DEFAULT 0,
    losses     INTEGER     NOT NULL DEFAULT 0,
    draws      INTEGER     NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS games (
    id          TEXT PRIMARY KEY,
    status      TEXT        NOT NULL,
    player_a    TEXT        NOT NULL,
    player_b    TEXT        NOT NULL DEFAULT '',
    options     JSONB       NOT NULL,
    seed        BIGINT      NOT NULL,
    winner      INTEGER,
    turns       INTEGER     NOT NULL DEFAULT 0,
    rated       BOOLEAN     NOT NULL DEFAULT false,
    created_at  TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS games_status_idx ON games (status, created_at DESC);

CREATE TABLE IF NOT EXISTS moves (
    game_id    TEXT        NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    seq        INTEGER     NOT NULL,
    side       INTEGER     NOT NULL,
    action     JSONB       NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (game_id, seq)
);
