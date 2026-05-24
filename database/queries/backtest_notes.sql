-- name: CreateNote :one
INSERT INTO backtest_notes (
    trade_id,
    stage,
    body
) VALUES (
    $1, $2, $3
)
RETURNING *;

-- name: GetNote :one
SELECT * FROM backtest_notes
WHERE id = $1;

-- name: ListNotesByTrade :many
SELECT * FROM backtest_notes
WHERE trade_id = $1
ORDER BY created_at ASC;

-- name: ListNotesByTradeAndStage :many
SELECT * FROM backtest_notes
WHERE trade_id = $1
  AND stage = $2
ORDER BY created_at ASC;

-- name: UpdateNote :one
UPDATE backtest_notes
SET body = $2
WHERE id = $1
RETURNING *;

-- name: DeleteNote :exec
DELETE FROM backtest_notes
WHERE id = $1;

-- name: DeleteNotesByTrade :exec
DELETE FROM backtest_notes
WHERE trade_id = $1;