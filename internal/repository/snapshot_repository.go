package repository

import (
	"context"
	"time"
	"zakaria-tajer/rulex-market-analytics/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

type SnapshotRepository struct {
	queries *db.Queries
	pool    db.DBTX
}

type SnapshotDateGroup struct {
	Symbol        string    `json:"symbol"`
	Instrument    string    `json:"instrument"`
	Date          time.Time `json:"date"`
	SnapshotCount int64     `json:"snapshot_count"`
	LatestID      int64     `json:"latest_id"`
	LatestAt      time.Time `json:"latest_at"`
}

func NewSnapshotRepository(dbConn db.DBTX) *SnapshotRepository {
	return &SnapshotRepository{
		queries: db.New(dbConn),
		pool:    dbConn,
	}
}

type CreateSnapshotParams struct {
	Instrument   string
	Symbol       string
	SpotPrice    pgtype.Numeric
	TotalGex     pgtype.Numeric
	TotalDex     pgtype.Numeric
	ZeroGamma    pgtype.Numeric
	Regime       pgtype.Text
	DdUpper      pgtype.Numeric
	DdLower      pgtype.Numeric
	PutCallRatio pgtype.Numeric
	RiskState    pgtype.Text
	RawJson      []byte
}

func (s *SnapshotRepository) CreateSnapshot(ctx context.Context, params CreateSnapshotParams) (db.Snapshot, error) {
	return s.queries.CreateSnapshot(ctx, db.CreateSnapshotParams{
		Instrument:   params.Instrument,
		Symbol:       params.Symbol,
		SpotPrice:    params.SpotPrice,
		TotalGex:     params.TotalGex,
		TotalDex:     params.TotalDex,
		ZeroGamma:    params.ZeroGamma,
		Regime:       params.Regime,
		DdUpper:      params.DdUpper,
		DdLower:      params.DdLower,
		PutCallRatio: params.PutCallRatio,
		RiskState:    params.RiskState,
		RawJson:      params.RawJson,
	})
}

func (s *SnapshotRepository) GetSnapshot(ctx context.Context, id int64) (db.Snapshot, error) {
	return s.queries.GetSnapshot(ctx, id)
}

func (s *SnapshotRepository) DeleteSnapshot(ctx context.Context, id int64) error {
	return s.queries.DeleteSnapshot(ctx, id)
}

func (s *SnapshotRepository) GetLatestSnapshotBySymbol(ctx context.Context, symbol string) (db.Snapshot, error) {
	return s.queries.GetLatestSnapshotBySymbol(ctx, symbol)
}

func (s *SnapshotRepository) ListSnapshotsBySymbol(ctx context.Context, symbol string, limit, offset int32) ([]db.Snapshot, error) {
	return s.queries.ListSnapshotsBySymbol(ctx, db.ListSnapshotsBySymbolParams{
		Symbol: symbol,
		Limit:  limit,
		Offset: offset,
	})
}

func (s *SnapshotRepository) ListSnapshotDates(ctx context.Context, symbol string) ([]SnapshotDateGroup, error) {
	const q = `
		SELECT symbol, instrument,
		       DATE_TRUNC('day', captured_at)::date AS date,
		       COUNT(*)                             AS snapshot_count,
		       MAX(id)                              AS latest_id,
		       MAX(captured_at)                     AS latest_at
		FROM snapshots
		WHERE symbol = $1
		GROUP BY symbol, instrument, DATE_TRUNC('day', captured_at)::date
		ORDER BY date DESC`

	rows, err := s.pool.Query(ctx, q, symbol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SnapshotDateGroup
	for rows.Next() {
		var g SnapshotDateGroup
		if err := rows.Scan(&g.Symbol, &g.Instrument, &g.Date, &g.SnapshotCount, &g.LatestID, &g.LatestAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *SnapshotRepository) ListSnapshotsByDate(ctx context.Context, symbol string, date time.Time) ([]db.Snapshot, error) {
	const q = `
		SELECT id, instrument, symbol, spot_price, total_gex, total_dex, zero_gamma,
		       regime, dd_upper, dd_lower, put_call_ratio, risk_state, raw_json, captured_at
		FROM snapshots
		WHERE symbol = $1
		  AND DATE_TRUNC('day', captured_at) = DATE_TRUNC('day', $2::timestamptz)
		ORDER BY captured_at DESC`

	rows, err := s.pool.Query(ctx, q, symbol, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []db.Snapshot
	for rows.Next() {
		var snap db.Snapshot
		if err := rows.Scan(
			&snap.ID, &snap.Instrument, &snap.Symbol,
			&snap.SpotPrice, &snap.TotalGex, &snap.TotalDex, &snap.ZeroGamma,
			&snap.Regime, &snap.DdUpper, &snap.DdLower,
			&snap.PutCallRatio, &snap.RiskState, &snap.RawJson, &snap.CapturedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, snap)
	}
	return out, rows.Err()
}
