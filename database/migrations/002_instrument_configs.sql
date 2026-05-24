-- +goose Up
CREATE TABLE IF NOT EXISTS instrument_configs (
    id BIGSERIAL PRIMARY KEY,
    label TEXT NOT NULL,
    symbol TEXT NOT NULL UNIQUE,
    config_symbol TEXT NOT NULL,
    contract TEXT NOT NULL DEFAULT '',
    eom TEXT NOT NULL DEFAULT '',
    monthly_contract TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO instrument_configs (label, symbol, config_symbol, contract, eom, monthly_contract)
VALUES
    ('Euro FX',         'E6M26',  'Euro', 'M3EK26', '',       'E6M26'),
    ('GBP FX',          'B6M26',  'GBP',  'M3BK26', '',       'B6M26'),
    ('Gold',            'GCM26',  'GC',   'IG1K26', 'GCM26',  ''),
    ('E-mini S&P 500',  'ESM26',  'ES',   'MW2K26', 'T8K26',  ''),
    ('E-mini Nasdaq',   'NQM26',  'NQ',   'MQ2K26', 'MQ6K26', ''),
    ('US Dollar Index', 'DXM26',  'DXY',  'DXM26',  '',       'DXM26')
ON CONFLICT (symbol) DO NOTHING;

-- +goose Down
DROP TABLE IF EXISTS instrument_configs;
