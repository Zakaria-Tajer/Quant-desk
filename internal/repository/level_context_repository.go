package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

// FIX BUG 9: This entire file is new. The backtest_level_context table was
// defined in the plan and used by the frontend but had no repository, service,
// or routes wired up.

type LevelContextRepository struct {
	queries *db.Queries
}

func NewLevelContextRepository(dbConn db.DBTX) *LevelContextRepository {
	return &LevelContextRepository{
		queries: db.New(dbConn),
	}
}

type CreateLevelContextParams struct {
	TradeID        int64
	Strike         pgtype.Numeric
	ZoneType       string
	GexValue       pgtype.Numeric
	DexValue       pgtype.Numeric
	IsAboveSpot    pgtype.Bool
	DistPct        pgtype.Numeric
	VelocitySignal pgtype.Text
}

func (r *LevelContextRepository) CreateLevelContext(ctx context.Context, params CreateLevelContextParams) (db.BacktestLevelContext, error) {
	return r.queries.CreateLevelContext(ctx, db.CreateLevelContextParams{
		TradeID:        params.TradeID,
		Strike:         params.Strike,
		ZoneType:       params.ZoneType,
		GexValue:       params.GexValue,
		DexValue:       params.DexValue,
		IsAboveSpot:    params.IsAboveSpot,
		DistPct:        params.DistPct,
		VelocitySignal: params.VelocitySignal,
	})
}

func (r *LevelContextRepository) ListLevelContextByTrade(ctx context.Context, tradeID int64) ([]db.BacktestLevelContext, error) {
	return r.queries.ListLevelContextByTrade(ctx, tradeID)
}
