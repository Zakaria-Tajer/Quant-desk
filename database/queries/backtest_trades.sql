-- name: CreateTrade :one
INSERT INTO backtest_trades (
    snapshot_id,
    instrument,
    symbol,
    level_type,
    bias,
    level_price,
    entry_price,
    stop_price,
    target_price,
    planned_rr,
    level_gex,
    level_dex,
    regime,
    zero_gamma_at_entry,
    total_gex_at_entry,
    total_dex_at_entry,
    velocity_signal,
    dte_at_entry
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18
)
RETURNING *;

-- name: GetTrade :one
SELECT * FROM backtest_trades
WHERE id = $1;

-- name: GetTradeWithOutcome :one
SELECT
    t.*,
    o.exit_price,
    o.exit_at,
    o.outcome,
    o.actual_pnl,
    o.actual_ticks,
    o.actual_rr,
    o.mae,
    o.mfe,
    o.what_happened
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.id = $1;

-- name: GetTradeWithDetails :one
SELECT
    t.*,
    o.exit_price,
    o.exit_at,
    o.outcome,
    o.actual_pnl,
    o.actual_ticks,
    o.actual_rr,
    o.mae,
    o.mfe,
    o.what_happened
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.id = $1;

-- name: ListOpenTrades :many
SELECT * FROM backtest_trades
WHERE status = 'open'
ORDER BY entered_at DESC;



-- name: ListTradesByInstrument :many
SELECT * FROM backtest_trades
WHERE instrument = $1
ORDER BY entered_at DESC
LIMIT $2 OFFSET $3;


-- name: ListTradesByLevelType :many
SELECT * FROM backtest_trades
WHERE level_type = $1
ORDER BY entered_at DESC
LIMIT $2 OFFSET $3;

-- name: ListTradesByRegime :many
SELECT * FROM backtest_trades
WHERE regime = $1
ORDER BY entered_at DESC
LIMIT $2 OFFSET $3;

-- name: ListTradesByVelocitySignal :many
SELECT * FROM backtest_trades
WHERE velocity_signal = $1
ORDER BY entered_at DESC
LIMIT $2 OFFSET $3;

-- name: ListTradesLinkedToSnapshot :many
SELECT * FROM backtest_trades
WHERE snapshot_id = $1
ORDER BY entered_at DESC;

-- name: ListRecentTrades :many
SELECT
    t.*,
    o.outcome,
    o.actual_pnl,
    o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
ORDER BY t.entered_at DESC
LIMIT $1 OFFSET $2;

-- name: UpdateTradeStatus :one
UPDATE backtest_trades
SET status = $2
WHERE id = $1
RETURNING *;

-- name: UpdateTradePrices :one
UPDATE backtest_trades
SET
    entry_price  = $2,
    stop_price   = $3,
    target_price = $4,
    planned_rr   = $5
WHERE id = $1
RETURNING *;

-- name: CancelTrade :one
UPDATE backtest_trades
SET status = 'cancelled'
WHERE id = $1
  AND status = 'open'
RETURNING *;

-- name: CloseTrade :one
UPDATE backtest_trades
SET status = 'closed'
WHERE id = $1
  AND status = 'open'
RETURNING *;

-- name: CountTradesByStatus :one
SELECT status, COUNT(*) AS count
FROM backtest_trades
WHERE status = $1
GROUP BY status;

-- name: DeleteTrade :exec
DELETE FROM backtest_trades
WHERE id = $1;




--------------------------------------


-- name: ListTradesByOutcome :many
SELECT t.*, o.outcome, o.actual_pnl, o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE o.outcome = $1
ORDER BY t.entered_at DESC
LIMIT $2 OFFSET $3;
 
-- Also update your existing list queries to LEFT JOIN outcomes so
-- TradeRow can render the outcome badge without a separate fetch:
 
-- name: ListAllTrades :many
SELECT t.*, o.outcome, o.actual_pnl, o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
ORDER BY t.entered_at DESC
LIMIT $1 OFFSET $2;
 
-- name: ListTradesByStatus :many
SELECT t.*, o.outcome, o.actual_pnl, o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = $1
ORDER BY t.entered_at DESC
LIMIT $2 OFFSET $3;
 
-- name: ListTradesBySymbol :many
SELECT t.*, o.outcome, o.actual_pnl, o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.symbol = $1
ORDER BY t.entered_at DESC
LIMIT $2 OFFSET $3;
 
-- name: ListTradesByStatusAndSymbol :many
SELECT t.*, o.outcome, o.actual_pnl, o.actual_rr
FROM backtest_trades t
LEFT JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = $1
  AND t.symbol = $2
ORDER BY t.entered_at DESC
LIMIT $3 OFFSET $4;