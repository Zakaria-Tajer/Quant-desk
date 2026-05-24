-- name: CreateSnapshot :one
INSERT INTO snapshots (
    instrument,
    symbol,
    spot_price,
    total_gex,
    total_dex,
    zero_gamma,
    regime,
    dd_upper,
    dd_lower,
    put_call_ratio,
    risk_state,
    raw_json
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
RETURNING *;

-- name: GetSnapshot :one
SELECT * FROM snapshots
WHERE id = $1;

-- name: GetLatestSnapshotBySymbol :one
SELECT * FROM snapshots
WHERE symbol = $1
ORDER BY captured_at DESC
LIMIT 1;

-- name: GetLatestSnapshotByInstrument :one
SELECT * FROM snapshots
WHERE instrument = $1
ORDER BY captured_at DESC
LIMIT 1;

-- name: ListSnapshotsBySymbol :many
SELECT * FROM snapshots
WHERE symbol = $1
ORDER BY captured_at DESC
LIMIT $2 OFFSET $3;

-- name: ListSnapshotsByInstrument :many
SELECT * FROM snapshots
WHERE instrument = $1
ORDER BY captured_at DESC
LIMIT $2 OFFSET $3;

-- name: ListSnapshotsBetween :many
SELECT * FROM snapshots
WHERE symbol = $1
  AND captured_at >= $2
  AND captured_at <= $3
ORDER BY captured_at ASC;

-- name: DeleteSnapshot :exec
DELETE FROM snapshots
WHERE id = $1;