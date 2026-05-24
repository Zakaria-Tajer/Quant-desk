-- name: CreateOutcome :one
INSERT INTO backtest_outcomes (
    trade_id,
    exit_price,
    exit_at,
    outcome,
    actual_pnl,
    actual_ticks,
    actual_rr,
    mae,
    mfe,
    what_happened
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
RETURNING *;

-- name: GetOutcomeByTradeID :one
SELECT * FROM backtest_outcomes
WHERE trade_id = $1;

-- name: GetOutcome :one
SELECT * FROM backtest_outcomes
WHERE id = $1;

-- name: UpdateOutcome :one
UPDATE backtest_outcomes
SET
    exit_price    = $2,
    exit_at       = $3,
    outcome       = $4,
    actual_pnl    = $5,
    actual_ticks  = $6,
    actual_rr     = $7,
    mae           = $8,
    mfe           = $9,
    what_happened = $10
WHERE trade_id = $1
RETURNING *;

-- name: UpdateMAEMFE :one
UPDATE backtest_outcomes
SET
    mae = $2,
    mfe = $3
WHERE trade_id = $1
RETURNING *;

-- name: UpdateWhatHappened :one
UPDATE backtest_outcomes
SET what_happened = $2
WHERE trade_id = $1
RETURNING *;

-- name: ListOutcomesByResult :many
SELECT
    o.*,
    t.symbol,
    t.instrument,
    t.level_type,
    t.bias,
    t.regime,
    t.velocity_signal,
    t.planned_rr,
    t.entered_at
FROM backtest_outcomes o
JOIN backtest_trades t ON t.id = o.trade_id
WHERE o.outcome = $1
ORDER BY o.exit_at DESC;

-- name: DeleteOutcome :exec
DELETE FROM backtest_outcomes
WHERE trade_id = $1;