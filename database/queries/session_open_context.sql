-- name: InsertSessionOpen :one
INSERT INTO session_open_context (
    symbol, config_symbol, session_date, open_price, snapshot_id,
    mhp_strike, open_vs_mhp, mhp_dist_pts,
    whp_strike, open_vs_whp, whp_dist_pts
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8,
    $9, $10, $11
)
ON CONFLICT (symbol, session_date) DO NOTHING
RETURNING *;

-- name: GetSessionOpenToday :one
SELECT * FROM session_open_context
WHERE symbol = $1
  AND session_date = CURRENT_DATE;

-- name: GetSessionOpenByDate :one
SELECT * FROM session_open_context
WHERE symbol = $1
  AND session_date = $2;

-- name: ListSessionOpen :many
SELECT * FROM session_open_context
WHERE symbol = $1
ORDER BY session_date DESC
LIMIT $2 OFFSET $3;

-- name: UpdateSessionOpenCrossed :one
UPDATE session_open_context SET
    mhp_crossed         = COALESCE(mhp_crossed, $2),
    mhp_crossed_minutes = COALESCE(mhp_crossed_minutes, $3),
    whp_crossed         = COALESCE(whp_crossed, $4),
    whp_crossed_minutes = COALESCE(whp_crossed_minutes, $5)
WHERE id = $1
RETURNING *;

-- name: FinalizeSessionOpen :exec
UPDATE session_open_context SET
    mhp_crossed = COALESCE(mhp_crossed, false),
    whp_crossed = COALESCE(whp_crossed, false)
WHERE symbol = $1
  AND session_date = CURRENT_DATE;

-- name: GetSessionOpenStats :one
SELECT
    COUNT(*)                                                         AS total_days,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'above')                   AS mhp_opened_above,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'below')                   AS mhp_opened_below,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'at')                      AS mhp_opened_at,
    COUNT(*) FILTER (WHERE mhp_crossed = true)                      AS mhp_crossed_count,
    COALESCE(AVG(mhp_crossed_minutes) FILTER (WHERE mhp_crossed = true), 0)::float8 AS mhp_avg_crossed_minutes,
    COUNT(*) FILTER (WHERE open_vs_whp = 'above')                   AS whp_opened_above,
    COUNT(*) FILTER (WHERE open_vs_whp = 'below')                   AS whp_opened_below,
    COUNT(*) FILTER (WHERE open_vs_whp = 'at')                      AS whp_opened_at,
    COUNT(*) FILTER (WHERE whp_crossed = true)                      AS whp_crossed_count,
    COALESCE(AVG(whp_crossed_minutes) FILTER (WHERE whp_crossed = true), 0)::float8 AS whp_avg_crossed_minutes
FROM session_open_context
WHERE symbol = $1
  AND mhp_crossed IS NOT NULL;
