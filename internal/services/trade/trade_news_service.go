package trade

import (
	"context"
	"strings"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type TradeNewsService struct {
	repo *repository.TradeNewsRepository
}

func NewTradeNewsService(repo *repository.TradeNewsRepository) *TradeNewsService {
	return &TradeNewsService{repo: repo}
}

func (s *TradeNewsService) List(ctx context.Context, limit int32) ([]repository.TradeNewsItem, error) {
	return s.repo.List(ctx, limit)
}

func (s *TradeNewsService) Upsert(
	ctx context.Context,
	headline string,
	source string,
	currency string,
	impact string,
	actualValue string,
	forecastValue string,
	previousValue string,
	eventAt *time.Time,
	newsDate *time.Time,
) (repository.TradeNewsItem, error) {
	return s.repo.Upsert(ctx, repository.UpsertTradeNewsParams{
		Headline:      strings.TrimSpace(headline),
		Source:        strings.TrimSpace(source),
		Currency:      strings.TrimSpace(currency),
		Impact:        strings.TrimSpace(impact),
		ActualValue:   strings.TrimSpace(actualValue),
		ForecastValue: strings.TrimSpace(forecastValue),
		PreviousValue: strings.TrimSpace(previousValue),
		EventAt:       eventAt,
		NewsDate:      newsDate,
	})
}

func (s *TradeNewsService) ReplaceTradeNews(ctx context.Context, tradeID int64, newsIDs []int64) error {
	return s.repo.ReplaceTradeNews(ctx, tradeID, newsIDs)
}

func (s *TradeNewsService) ListByTrade(ctx context.Context, tradeID int64) ([]repository.TradeNewsItem, error) {
	return s.repo.ListByTrade(ctx, tradeID)
}
