-- +goose Up
CREATE TABLE weekly_open_stats (
    id                       BIGSERIAL PRIMARY KEY,
    symbol                   TEXT NOT NULL,
    week_start               DATE NOT NULL,
    week_end                 DATE NOT NULL,

    total_sessions           INTEGER NOT NULL DEFAULT 0,

    mhp_opened_above         INTEGER NOT NULL DEFAULT 0,
    mhp_opened_below         INTEGER NOT NULL DEFAULT 0,
    mhp_opened_at            INTEGER NOT NULL DEFAULT 0,
    mhp_crossed_count        INTEGER NOT NULL DEFAULT 0,
    mhp_crossed_pct          NUMERIC(6,2),
    mhp_avg_crossed_minutes  NUMERIC(8,2),

    whp_opened_above         INTEGER NOT NULL DEFAULT 0,
    whp_opened_below         INTEGER NOT NULL DEFAULT 0,
    whp_opened_at            INTEGER NOT NULL DEFAULT 0,
    whp_crossed_count        INTEGER NOT NULL DEFAULT 0,
    whp_crossed_pct          NUMERIC(6,2),
    whp_avg_crossed_minutes  NUMERIC(8,2),

    generated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),

    UNIQUE(symbol, week_start)
);

CREATE INDEX IF NOT EXISTS idx_weekly_open_stats_symbol_week
    ON weekly_open_stats(symbol, week_start DESC);

-- +goose Down
DROP TABLE IF EXISTS weekly_open_stats;
