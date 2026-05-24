-- +goose Up
ALTER TABLE backtest_news
    ADD COLUMN IF NOT EXISTS currency TEXT,
    ADD COLUMN IF NOT EXISTS impact TEXT,
    ADD COLUMN IF NOT EXISTS actual_value TEXT,
    ADD COLUMN IF NOT EXISTS forecast_value TEXT,
    ADD COLUMN IF NOT EXISTS previous_value TEXT,
    ADD COLUMN IF NOT EXISTS event_at TIMESTAMPTZ;

ALTER TABLE backtest_news
    DROP CONSTRAINT IF EXISTS backtest_news_headline_date_unique;

ALTER TABLE backtest_news
    DROP CONSTRAINT IF EXISTS backtest_news_impact_check;

ALTER TABLE backtest_news
    ADD CONSTRAINT backtest_news_impact_check
        CHECK (impact IS NULL OR impact IN ('low', 'medium', 'high'));

-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'backtest_news_headline_date_currency_unique'
    ) THEN
        ALTER TABLE backtest_news
            ADD CONSTRAINT backtest_news_headline_date_currency_unique
                UNIQUE (headline, news_date, currency);
    END IF;
END;
$$;
-- +goose StatementEnd

-- +goose Down
ALTER TABLE backtest_news DROP CONSTRAINT IF EXISTS backtest_news_headline_date_currency_unique;
ALTER TABLE backtest_news DROP CONSTRAINT IF EXISTS backtest_news_impact_check;
ALTER TABLE backtest_news
    ADD CONSTRAINT backtest_news_headline_date_unique UNIQUE (headline, news_date);
ALTER TABLE backtest_news DROP COLUMN IF EXISTS event_at;
ALTER TABLE backtest_news DROP COLUMN IF EXISTS previous_value;
ALTER TABLE backtest_news DROP COLUMN IF EXISTS forecast_value;
ALTER TABLE backtest_news DROP COLUMN IF EXISTS actual_value;
ALTER TABLE backtest_news DROP COLUMN IF EXISTS impact;
ALTER TABLE backtest_news DROP COLUMN IF EXISTS currency;
