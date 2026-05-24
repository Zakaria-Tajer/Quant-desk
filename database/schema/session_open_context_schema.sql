CREATE TABLE IF NOT EXISTS session_open_context (
    id                   BIGSERIAL PRIMARY KEY,
    symbol               TEXT NOT NULL,
    config_symbol        TEXT NOT NULL,
    session_date         DATE NOT NULL,

    open_price           NUMERIC(10,4) NOT NULL,
    snapshot_id          BIGINT REFERENCES snapshots(id) ON DELETE SET NULL,

    mhp_strike           NUMERIC(10,4),
    open_vs_mhp          TEXT NOT NULL CHECK (open_vs_mhp IN ('above', 'below', 'at')),
    mhp_dist_pts         NUMERIC(10,4),
    mhp_crossed          BOOLEAN,
    mhp_crossed_minutes  INTEGER,

    whp_strike           NUMERIC(10,4),
    open_vs_whp          TEXT NOT NULL CHECK (open_vs_whp IN ('above', 'below', 'at')),
    whp_dist_pts         NUMERIC(10,4),
    whp_crossed          BOOLEAN,
    whp_crossed_minutes  INTEGER,

    captured_at          TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE(symbol, session_date)
);

CREATE INDEX IF NOT EXISTS idx_session_open_symbol_date
    ON session_open_context(symbol, session_date DESC);
