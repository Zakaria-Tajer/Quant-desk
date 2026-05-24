-- Backtest trade lifecycle schema.
-- This file is read by sqlc as part of the current database schema.

CREATE TABLE IF NOT EXISTS snapshots (
    id BIGSERIAL PRIMARY KEY,
    instrument TEXT NOT NULL,
    symbol TEXT NOT NULL,
    spot_price NUMERIC(10, 4),
    total_gex NUMERIC(20, 6),
    total_dex NUMERIC(20, 6),
    zero_gamma NUMERIC(10, 4),
    regime TEXT,
    dd_upper NUMERIC(10, 4),
    dd_lower NUMERIC(10, 4),
    put_call_ratio NUMERIC(8, 4),
    risk_state TEXT,
    raw_json JSONB NOT NULL,
    captured_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS backtest_trades (
    id BIGSERIAL PRIMARY KEY,
    snapshot_id BIGINT REFERENCES snapshots(id) ON DELETE RESTRICT,
    instrument TEXT NOT NULL,
    symbol TEXT NOT NULL,
    level_type TEXT NOT NULL,
    bias TEXT NOT NULL,
    level_price NUMERIC(10, 4) NOT NULL,
    entry_price NUMERIC(10, 4) NOT NULL,
    stop_price NUMERIC(10, 4) NOT NULL,
    target_price NUMERIC(10, 4) NOT NULL,
    planned_rr NUMERIC(6, 2),
    level_gex NUMERIC(20, 6),
    level_dex NUMERIC(20, 6),
    regime TEXT,
    zero_gamma_at_entry NUMERIC(10, 4),
    total_gex_at_entry NUMERIC(20, 6),
    total_dex_at_entry NUMERIC(20, 6),
    velocity_signal TEXT,
    dte_at_entry INTEGER,
    status TEXT NOT NULL DEFAULT 'open',
    entered_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT backtest_trades_status_check
        CHECK (status IN ('open', 'closed', 'cancelled'))
);

CREATE TABLE IF NOT EXISTS backtest_outcomes (
    id BIGSERIAL PRIMARY KEY,
    trade_id BIGINT NOT NULL UNIQUE REFERENCES backtest_trades(id) ON DELETE CASCADE,
    exit_price NUMERIC(10, 4) NOT NULL,
    exit_at TIMESTAMPTZ NOT NULL,
    outcome TEXT NOT NULL,
    actual_pnl NUMERIC(12, 4),
    actual_ticks NUMERIC(10, 2),
    actual_rr NUMERIC(6, 2),
    mae NUMERIC(10, 4),
    mfe NUMERIC(10, 4),
    what_happened TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT backtest_outcomes_outcome_check
        CHECK (outcome IN ('win', 'loss', 'breakeven'))
);

CREATE TABLE IF NOT EXISTS backtest_notes (
    id BIGSERIAL PRIMARY KEY,
    trade_id BIGINT NOT NULL REFERENCES backtest_trades(id) ON DELETE CASCADE,
    stage TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT backtest_notes_stage_check
        CHECK (stage IN ('pre_entry', 'during', 'post_exit'))
);

CREATE TABLE IF NOT EXISTS backtest_screenshots (
    id BIGSERIAL PRIMARY KEY,
    trade_id BIGINT NOT NULL REFERENCES backtest_trades(id) ON DELETE CASCADE,
    label TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS backtest_level_context (
    id BIGSERIAL PRIMARY KEY,
    trade_id BIGINT NOT NULL REFERENCES backtest_trades(id) ON DELETE CASCADE,
    strike NUMERIC(10, 4) NOT NULL,
    zone_type TEXT NOT NULL,
    gex_value NUMERIC(20, 6),
    dex_value NUMERIC(20, 6),
    is_above_spot BOOLEAN,
    dist_pct NUMERIC(8, 4),
    velocity_signal TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS backtest_news (
    id BIGSERIAL PRIMARY KEY,
    headline TEXT NOT NULL,
    source TEXT,
    currency TEXT,
    impact TEXT,
    actual_value TEXT,
    forecast_value TEXT,
    previous_value TEXT,
    event_at TIMESTAMPTZ,
    news_date DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT backtest_news_impact_check
        CHECK (impact IS NULL OR impact IN ('low', 'medium', 'high')),
    CONSTRAINT backtest_news_headline_date_currency_unique
        UNIQUE (headline, news_date, currency)
);

CREATE TABLE IF NOT EXISTS backtest_trade_news (
    trade_id BIGINT NOT NULL REFERENCES backtest_trades(id) ON DELETE CASCADE,
    news_id BIGINT NOT NULL REFERENCES backtest_news(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (trade_id, news_id)
);

CREATE INDEX IF NOT EXISTS idx_snapshots_symbol_captured_at
    ON snapshots(symbol, captured_at DESC);

CREATE INDEX IF NOT EXISTS idx_snapshots_instrument_captured_at
    ON snapshots(instrument, captured_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_snapshot_id
    ON backtest_trades(snapshot_id);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_status_entered_at
    ON backtest_trades(status, entered_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_symbol_entered_at
    ON backtest_trades(symbol, entered_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_instrument_entered_at
    ON backtest_trades(instrument, entered_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_level_type
    ON backtest_trades(level_type);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_regime
    ON backtest_trades(regime);

CREATE INDEX IF NOT EXISTS idx_backtest_trades_velocity_signal
    ON backtest_trades(velocity_signal);

CREATE INDEX IF NOT EXISTS idx_backtest_outcomes_trade_id
    ON backtest_outcomes(trade_id);

CREATE INDEX IF NOT EXISTS idx_backtest_outcomes_outcome
    ON backtest_outcomes(outcome);

CREATE INDEX IF NOT EXISTS idx_backtest_notes_trade_created_at
    ON backtest_notes(trade_id, created_at);

CREATE INDEX IF NOT EXISTS idx_backtest_screenshots_trade_created_at
    ON backtest_screenshots(trade_id, created_at);

CREATE INDEX IF NOT EXISTS idx_backtest_level_context_trade_id
    ON backtest_level_context(trade_id);

CREATE INDEX IF NOT EXISTS idx_backtest_level_context_zone_type
    ON backtest_level_context(zone_type);

CREATE INDEX IF NOT EXISTS idx_backtest_news_news_date
    ON backtest_news(news_date DESC, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trade_news_news_id
    ON backtest_trade_news(news_id);

CREATE OR REPLACE FUNCTION set_backtest_trades_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_trigger
        WHERE tgname = 'trg_backtest_trades_updated_at'
    ) THEN
        CREATE TRIGGER trg_backtest_trades_updated_at
        BEFORE UPDATE ON backtest_trades
        FOR EACH ROW
        EXECUTE FUNCTION set_backtest_trades_updated_at();
    END IF;
END;
$$;
