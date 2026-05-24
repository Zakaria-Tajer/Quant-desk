-- +goose Up
CREATE TABLE IF NOT EXISTS backtest_news (
    id BIGSERIAL PRIMARY KEY,
    headline TEXT NOT NULL,
    source TEXT,
    news_date DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT backtest_news_headline_date_unique
        UNIQUE (headline, news_date)
);

CREATE TABLE IF NOT EXISTS backtest_trade_news (
    trade_id BIGINT NOT NULL REFERENCES backtest_trades(id) ON DELETE CASCADE,
    news_id BIGINT NOT NULL REFERENCES backtest_news(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (trade_id, news_id)
);

CREATE INDEX IF NOT EXISTS idx_backtest_news_news_date
    ON backtest_news(news_date DESC, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_backtest_trade_news_news_id
    ON backtest_trade_news(news_id);

-- +goose Down
DROP TABLE IF EXISTS backtest_trade_news;
DROP TABLE IF EXISTS backtest_news;
