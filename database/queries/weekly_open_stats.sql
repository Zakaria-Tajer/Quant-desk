-- name: UpsertWeeklyOpenStats :one
INSERT INTO weekly_open_stats (
    symbol,
    week_start,
    week_end,
    total_sessions,
    mhp_opened_above,
    mhp_opened_below,
    mhp_opened_at,
    mhp_crossed_count,
    mhp_crossed_pct,
    mhp_avg_crossed_minutes,
    whp_opened_above,
    whp_opened_below,
    whp_opened_at,
    whp_crossed_count,
    whp_crossed_pct,
    whp_avg_crossed_minutes
)
SELECT
    $1                                                                                   AS symbol,
    DATE_TRUNC('week', CURRENT_DATE AT TIME ZONE 'America/New_York')::date               AS week_start,
    (DATE_TRUNC('week', CURRENT_DATE AT TIME ZONE 'America/New_York') + INTERVAL '4 days')::date AS week_end,
    COUNT(*)                                                                             AS total_sessions,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'above')                                       AS mhp_opened_above,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'below')                                       AS mhp_opened_below,
    COUNT(*) FILTER (WHERE open_vs_mhp = 'at')                                          AS mhp_opened_at,
    COUNT(*) FILTER (WHERE mhp_crossed = true)                                          AS mhp_crossed_count,
    ROUND(
        COUNT(*) FILTER (WHERE mhp_crossed = true)::numeric
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                                                    AS mhp_crossed_pct,
    ROUND(AVG(mhp_crossed_minutes) FILTER (WHERE mhp_crossed = true)::numeric, 2)       AS mhp_avg_crossed_minutes,
    COUNT(*) FILTER (WHERE open_vs_whp = 'above')                                       AS whp_opened_above,
    COUNT(*) FILTER (WHERE open_vs_whp = 'below')                                       AS whp_opened_below,
    COUNT(*) FILTER (WHERE open_vs_whp = 'at')                                          AS whp_opened_at,
    COUNT(*) FILTER (WHERE whp_crossed = true)                                          AS whp_crossed_count,
    ROUND(
        COUNT(*) FILTER (WHERE whp_crossed = true)::numeric
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                                                    AS whp_crossed_pct,
    ROUND(AVG(whp_crossed_minutes) FILTER (WHERE whp_crossed = true)::numeric, 2)       AS whp_avg_crossed_minutes
FROM session_open_context
WHERE symbol = $1
  AND session_date >= DATE_TRUNC('week', CURRENT_DATE AT TIME ZONE 'America/New_York')::date
  AND session_date <= (DATE_TRUNC('week', CURRENT_DATE AT TIME ZONE 'America/New_York') + INTERVAL '4 days')::date
ON CONFLICT (symbol, week_start) DO UPDATE SET
    week_end                = EXCLUDED.week_end,
    total_sessions          = EXCLUDED.total_sessions,
    mhp_opened_above        = EXCLUDED.mhp_opened_above,
    mhp_opened_below        = EXCLUDED.mhp_opened_below,
    mhp_opened_at           = EXCLUDED.mhp_opened_at,
    mhp_crossed_count       = EXCLUDED.mhp_crossed_count,
    mhp_crossed_pct         = EXCLUDED.mhp_crossed_pct,
    mhp_avg_crossed_minutes = EXCLUDED.mhp_avg_crossed_minutes,
    whp_opened_above        = EXCLUDED.whp_opened_above,
    whp_opened_below        = EXCLUDED.whp_opened_below,
    whp_opened_at           = EXCLUDED.whp_opened_at,
    whp_crossed_count       = EXCLUDED.whp_crossed_count,
    whp_crossed_pct         = EXCLUDED.whp_crossed_pct,
    whp_avg_crossed_minutes = EXCLUDED.whp_avg_crossed_minutes,
    generated_at            = now()
RETURNING *;

-- name: ListWeeklyOpenStats :many
SELECT * FROM weekly_open_stats
WHERE symbol = $1
ORDER BY week_start DESC
LIMIT $2 OFFSET $3;

-- name: GetLatestWeeklyOpenStats :one
SELECT * FROM weekly_open_stats
WHERE symbol = $1
ORDER BY week_start DESC
LIMIT 1;
