-- name: ListInstrumentConfigs :many
SELECT * FROM instrument_configs
ORDER BY label ASC;

-- name: GetInstrumentConfig :one
SELECT * FROM instrument_configs
WHERE id = $1;

-- name: CreateInstrumentConfig :one
INSERT INTO instrument_configs (
    label, symbol, config_symbol, contract, eom, monthly_contract
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: UpdateInstrumentConfig :one
UPDATE instrument_configs SET
    label            = $2,
    symbol           = $3,
    config_symbol    = $4,
    contract         = $5,
    eom              = $6,
    monthly_contract = $7,
    updated_at       = now()
WHERE id = $1
RETURNING *;

-- name: DeleteInstrumentConfig :exec
DELETE FROM instrument_configs
WHERE id = $1;
