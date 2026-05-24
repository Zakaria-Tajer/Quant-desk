-- name: GetOutcomeSummary :one
-- Overall win rate, avg R:R, total PnL across all closed trades
SELECT
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    COUNT(*) FILTER (WHERE o.outcome = 'breakeven')                AS breakevens,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(AVG(t.planned_rr), 2)                                    AS avg_planned_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl,
    ROUND(AVG(o.actual_pnl), 4)                                    AS avg_pnl,
    ROUND(AVG(o.mae), 4)                                           AS avg_mae,
    ROUND(AVG(o.mfe), 4)                                           AS avg_mfe
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed';

-- name: GetWinRateByLevelType :many
-- Win rate and R:R grouped by zone type — shows which setups have real edge
SELECT
    t.level_type,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(AVG(t.planned_rr), 2)                                    AS avg_planned_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl,
    ROUND(AVG(o.mae), 4)                                           AS avg_mae,
    ROUND(AVG(o.mfe), 4)                                           AS avg_mfe
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.level_type
ORDER BY win_rate_pct DESC, total_trades DESC;

-- name: GetWinRateByRegime :many
-- Win rate split by LONG_GAMMA vs SHORT_GAMMA — tells you which regime favors your setups
SELECT
    t.regime,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl,
    ROUND(AVG(o.mae), 4)                                           AS avg_mae
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
  AND t.regime IS NOT NULL
GROUP BY t.regime
ORDER BY win_rate_pct DESC;

-- name: GetWinRateByVelocitySignal :many
-- Does trading a building level vs collapsing level affect outcomes?
SELECT
    t.velocity_signal,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
  AND t.velocity_signal IS NOT NULL
GROUP BY t.velocity_signal
ORDER BY win_rate_pct DESC;

-- name: GetWinRateByBias :many
-- Win rate by trade direction — are longs or shorts performing better?
SELECT
    t.bias,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.bias
ORDER BY win_rate_pct DESC;

-- name: GetWinRateBySymbol :many
-- Performance per instrument
SELECT
    t.symbol,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.symbol
ORDER BY total_pnl DESC;

-- name: GetBestPerformingZones :many
-- Top zone types ranked by combined win rate + avg R:R — where your real edge is
SELECT
    t.level_type,
    COUNT(*)                                                        AS total_trades,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl,
    ROUND(
        (COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100)
        + (AVG(o.actual_rr) * 10), 2
    )                                                               AS edge_score
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.level_type
HAVING COUNT(*) >= 3
ORDER BY edge_score DESC
LIMIT 5;

-- name: GetWorstPerformingZones :many
-- Bottom zone types — where you are losing edge and should stop trading
SELECT
    t.level_type,
    COUNT(*)                                                        AS total_trades,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr,
    ROUND(SUM(o.actual_pnl), 4)                                    AS total_pnl
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.level_type
HAVING COUNT(*) >= 3
ORDER BY total_pnl ASC
LIMIT 5;

-- name: GetMAEMFEByLevelType :many
-- Stop and target sizing analysis by zone type
-- High avg MAE = stops too tight for that zone
-- High avg MFE vs avg PnL = you are leaving R on the table
SELECT
    t.level_type,
    COUNT(*)                                                        AS total_trades,
    ROUND(AVG(o.mae), 4)                                           AS avg_mae,
    ROUND(AVG(o.mfe), 4)                                           AS avg_mfe,
    ROUND(AVG(o.actual_pnl), 4)                                    AS avg_pnl,
    ROUND(AVG(o.mfe) - AVG(o.actual_pnl), 4)                      AS avg_left_on_table,
    ROUND(AVG(t.stop_price - t.entry_price), 4)                    AS avg_planned_stop_dist
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
GROUP BY t.level_type
HAVING COUNT(*) >= 3
ORDER BY avg_mae DESC;

-- name: GetPnLByDay :many
-- Daily PnL summary — spot losing streaks and best days
SELECT
    DATE(o.exit_at)                                                 AS trade_date,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    COUNT(*) FILTER (WHERE o.outcome = 'loss')                     AS losses,
    ROUND(SUM(o.actual_pnl), 4)                                    AS daily_pnl,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_rr
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
  AND t.symbol = $1
GROUP BY DATE(o.exit_at)
ORDER BY trade_date DESC;

-- name: GetPnLCumulative :many
-- Running cumulative PnL per closed trade — for equity curve
SELECT
    t.id                                                            AS trade_id,
    t.symbol,
    t.level_type,
    t.bias,
    o.outcome,
    o.actual_pnl,
    o.exit_at,
    SUM(o.actual_pnl) OVER (
        ORDER BY o.exit_at
        ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW
    )                                                               AS cumulative_pnl
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
  AND t.symbol = $1
ORDER BY o.exit_at ASC;

-- name: GetRRDistribution :many
-- Bucket actual R:R into ranges to see your outcome distribution
SELECT
    CASE
        WHEN o.actual_rr < 0           THEN 'loss'
        WHEN o.actual_rr = 0           THEN 'breakeven'
        WHEN o.actual_rr < 1           THEN '0-1R'
        WHEN o.actual_rr < 2           THEN '1-2R'
        WHEN o.actual_rr < 3           THEN '2-3R'
        ELSE '3R+'
    END                                                             AS rr_bucket,
    COUNT(*)                                                        AS count,
    ROUND(AVG(o.actual_pnl), 4)                                    AS avg_pnl
FROM backtest_outcomes o
JOIN backtest_trades t ON t.id = o.trade_id
WHERE t.status = 'closed'
GROUP BY rr_bucket
ORDER BY min(o.actual_rr);

-- name: GetLevelTypeRegimeCrossTab :many
-- Cross-tab: win rate for each level_type × regime combination
-- This is where you find context-dependent edge
SELECT
    t.level_type,
    t.regime,
    COUNT(*)                                                        AS total_trades,
    COUNT(*) FILTER (WHERE o.outcome = 'win')                      AS wins,
    ROUND(
        COUNT(*) FILTER (WHERE o.outcome = 'win')::NUMERIC
        / NULLIF(COUNT(*), 0) * 100, 2
    )                                                               AS win_rate_pct,
    ROUND(AVG(o.actual_rr), 2)                                     AS avg_actual_rr
FROM backtest_trades t
JOIN backtest_outcomes o ON o.trade_id = t.id
WHERE t.status = 'closed'
  AND t.regime IS NOT NULL
GROUP BY t.level_type, t.regime
HAVING COUNT(*) >= 2
ORDER BY t.level_type, win_rate_pct DESC;