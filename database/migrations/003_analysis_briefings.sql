-- +goose Up
CREATE TABLE IF NOT EXISTS analysis_briefings (
    id          BIGSERIAL PRIMARY KEY,
    symbol      TEXT NOT NULL,
    spot_price  NUMERIC(10, 4),
    total_gex   NUMERIC(20, 6),
    regime      TEXT,
    analysis    TEXT NOT NULL,
    model       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_briefings_symbol_created
    ON analysis_briefings (symbol, created_at DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_briefings_symbol_created;
DROP TABLE IF EXISTS analysis_briefings;
