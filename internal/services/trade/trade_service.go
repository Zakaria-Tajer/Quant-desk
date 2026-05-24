package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type TradeService struct {
	tradeRepo  *repository.TradeRepository
	outcomeSvc *OutcomeService
}

func NewTradeService(tradeRepo *repository.TradeRepository, outcomeSvc *OutcomeService) *TradeService {
	return &TradeService{tradeRepo: tradeRepo, outcomeSvc: outcomeSvc}
}

func (s *TradeService) CreateTrade(ctx context.Context, params repository.CreateTradeParams) (db.BacktestTrade, error) {
	return s.tradeRepo.CreateTrade(ctx, params)
}

func (s *TradeService) GetTrade(ctx context.Context, id int64) (db.BacktestTrade, error) {
	return s.tradeRepo.GetTrade(ctx, id)
}

func (s *TradeService) GetTradeWithDetails(ctx context.Context, id int64) (db.GetTradeWithDetailsRow, error) {
	return s.tradeRepo.GetTradeWithDetails(ctx, id)
}

func (s *TradeService) ListOpenTrades(ctx context.Context) ([]db.BacktestTrade, error) {
	return s.tradeRepo.ListOpenTrades(ctx)
}

func (s *TradeService) ListTradesBySymbol(ctx context.Context, symbol string, limit, offset int32) ([]db.ListTradesBySymbolRow, error) {
	return s.tradeRepo.ListTradesBySymbol(ctx, symbol, limit, offset)
}

func (s *TradeService) ListTrades(ctx context.Context, status *string, symbol *string, limit, offset int32) ([]any, error) {
	return s.tradeRepo.ListTrades(ctx, status, symbol, limit, offset)
}

func (s *TradeService) UpdateTradeStatus(ctx context.Context, id int64, status string) (db.BacktestTrade, error) {
	return s.tradeRepo.UpdateTradeStatus(ctx, id, status)
}

func (s *TradeService) CloseTrade(ctx context.Context, id int64, params repository.CreateOutcomeParams) (db.BacktestTrade, db.BacktestOutcome, error) {
	trade, err := s.tradeRepo.CloseTrade(ctx, id)
	if err != nil {
		return trade, db.BacktestOutcome{}, err
	}

	outcome, err := s.outcomeSvc.CreateOutcome(ctx, params)
	if err != nil {
		return trade, outcome, err
	}

	return trade, outcome, nil
}

func (s *TradeService) CancelTrade(ctx context.Context, id int64) (db.BacktestTrade, error) {
	return s.tradeRepo.CancelTrade(ctx, id)
}
