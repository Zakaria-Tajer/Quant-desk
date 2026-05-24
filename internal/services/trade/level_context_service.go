package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

// FIX BUG 9: New service for backtest_level_context.

type LevelContextService struct {
	repo *repository.LevelContextRepository
}

func NewLevelContextService(repo *repository.LevelContextRepository) *LevelContextService {
	return &LevelContextService{repo: repo}
}

func (s *LevelContextService) CreateLevelContext(ctx context.Context, params repository.CreateLevelContextParams) (db.BacktestLevelContext, error) {
	return s.repo.CreateLevelContext(ctx, params)
}

func (s *LevelContextService) ListLevelContextByTrade(ctx context.Context, tradeID int64) ([]db.BacktestLevelContext, error) {
	return s.repo.ListLevelContextByTrade(ctx, tradeID)
}