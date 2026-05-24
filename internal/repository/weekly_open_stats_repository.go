package repository

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
)

type WeeklyOpenStatsRepository struct {
	queries *db.Queries
}

func NewWeeklyOpenStatsRepository(dbConn db.DBTX) *WeeklyOpenStatsRepository {
	return &WeeklyOpenStatsRepository{queries: db.New(dbConn)}
}

func (r *WeeklyOpenStatsRepository) Upsert(ctx context.Context, symbol string) (db.WeeklyOpenStat, error) {
	return r.queries.UpsertWeeklyOpenStats(ctx, symbol)
}

func (r *WeeklyOpenStatsRepository) List(ctx context.Context, symbol string, limit, offset int32) ([]db.WeeklyOpenStat, error) {
	return r.queries.ListWeeklyOpenStats(ctx, db.ListWeeklyOpenStatsParams{
		Symbol: symbol,
		Limit:  limit,
		Offset: offset,
	})
}

func (r *WeeklyOpenStatsRepository) GetLatest(ctx context.Context, symbol string) (db.WeeklyOpenStat, error) {
	return r.queries.GetLatestWeeklyOpenStats(ctx, symbol)
}
