package repository

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/utils"
)

type BriefingRepository struct {
	queries *db.Queries
}

func NewBriefingRepository(dbConn db.DBTX) *BriefingRepository {
	return &BriefingRepository{queries: db.New(dbConn)}
}

type CreateBriefingParams struct {
	Symbol    string
	SpotPrice float64
	TotalGex  float64
	Regime    string
	Analysis  string
	Model     string
}

func (r *BriefingRepository) Create(ctx context.Context, p CreateBriefingParams) (db.AnalysisBriefing, error) {
	return r.queries.CreateBriefing(ctx, db.CreateBriefingParams{
		Symbol:    p.Symbol,
		SpotPrice: utils.FloatToNumeric(p.SpotPrice),
		TotalGex:  utils.FloatToNumeric(p.TotalGex),
		Regime:    utils.StringToText(p.Regime),
		Analysis:  p.Analysis,
		Model:     p.Model,
	})
}

func (r *BriefingRepository) ListBySymbol(ctx context.Context, symbol string, limit int32) ([]db.AnalysisBriefing, error) {
	return r.queries.ListBriefingsBySymbol(ctx, db.ListBriefingsBySymbolParams{
		Symbol: symbol,
		Limit:  limit,
	})
}

func (r *BriefingRepository) GetLatest(ctx context.Context, symbol string) (db.AnalysisBriefing, error) {
	return r.queries.GetLatestBriefing(ctx, symbol)
}
