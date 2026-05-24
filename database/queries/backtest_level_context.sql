-- name: CreateLevelContext :one
INSERT INTO backtest_level_context (
    trade_id,
    strike,
    zone_type,
    gex_value,
    dex_value,
    is_above_spot,
    dist_pct,
    velocity_signal
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
)
RETURNING *;



-- name: GetLevelContext :one
SELECT * FROM backtest_level_context
WHERE id = $1;

-- name: ListLevelContextByTrade :many
SELECT * FROM backtest_level_context
WHERE trade_id = $1
ORDER BY dist_pct ASC;

-- name: ListLevelContextByZoneType :many
SELECT * FROM backtest_level_context
WHERE trade_id = $1
  AND zone_type = $2
ORDER BY dist_pct ASC;

-- name: DeleteLevelContextByTrade :exec
DELETE FROM backtest_level_context
WHERE trade_id = $1;


