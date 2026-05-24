-- name: CreateBriefing :one
INSERT INTO analysis_briefings (symbol, spot_price, total_gex, regime, analysis, model)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListBriefingsBySymbol :many
SELECT * FROM analysis_briefings
WHERE symbol = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetLatestBriefing :one
SELECT * FROM analysis_briefings
WHERE symbol = $1
ORDER BY created_at DESC
LIMIT 1;
