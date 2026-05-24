package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"
)

type ScreenshotRepository struct {
	queries *db.Queries
}

func NewScreenshotRepository(dbConn db.DBTX) *ScreenshotRepository {
	return &ScreenshotRepository{
		queries: db.New(dbConn),
	}
}

type CreateScreenshotParams struct {
	TradeID     int64
	Label       string
	StoragePath string
}

func (r *ScreenshotRepository) CreateScreenshot(ctx context.Context, params CreateScreenshotParams) (db.BacktestScreenshot, error) {
	return r.queries.CreateScreenshot(ctx, db.CreateScreenshotParams{
		TradeID:     params.TradeID,
		Label:       params.Label,
		StoragePath: params.StoragePath,
	})
}

func (r *ScreenshotRepository) ListScreenshotsByTrade(ctx context.Context, tradeID int64) ([]db.BacktestScreenshot, error) {
	return r.queries.ListScreenshotsByTrade(ctx, tradeID)
}

func (r *ScreenshotRepository) DeleteScreenshot(ctx context.Context, id int64) error {
	return r.queries.DeleteScreenshot(ctx, id)
}

func (r *ScreenshotRepository) DeleteScreenshotsByTrade(ctx context.Context, tradeID int64) error {
	return r.queries.DeleteScreenshotsByTrade(ctx, tradeID)
}
