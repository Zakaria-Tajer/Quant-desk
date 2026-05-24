-- name: CreateScreenshot :one
INSERT INTO backtest_screenshots (
    trade_id,
    label,
    storage_path
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: GetScreenshot :one
SELECT * FROM backtest_screenshots
WHERE id = $1;

-- name: ListScreenshotsByTrade :many
SELECT * FROM backtest_screenshots
WHERE trade_id = $1
ORDER BY created_at ASC;

-- name: UpdateScreenshotLabel :one
UPDATE backtest_screenshots
SET label = $2
WHERE id = $1
RETURNING *;

-- name: DeleteScreenshot :exec
DELETE FROM backtest_screenshots
WHERE id = $1;

-- name: DeleteScreenshotsByTrade :exec
DELETE FROM backtest_screenshots
WHERE trade_id = $1;