package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type OutcomeService struct {
	outcomeRepo *repository.OutcomeRepository
}

func NewOutcomeService(outcomeRepo *repository.OutcomeRepository) *OutcomeService {
	return &OutcomeService{outcomeRepo: outcomeRepo}
}

func (s *OutcomeService) CreateOutcome(ctx context.Context, params repository.CreateOutcomeParams) (db.BacktestOutcome, error) {
	return s.outcomeRepo.CreateOutcome(ctx, params)
}
