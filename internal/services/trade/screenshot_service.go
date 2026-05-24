package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type ScreenshotService struct {
	screenshotRepo *repository.ScreenshotRepository
}

func NewScreenshotService(screenshotRepo *repository.ScreenshotRepository) *ScreenshotService {
	return &ScreenshotService{screenshotRepo: screenshotRepo}
}

func (s *ScreenshotService) CreateScreenshot(ctx context.Context, params repository.CreateScreenshotParams) (db.BacktestScreenshot, error) {
	return s.screenshotRepo.CreateScreenshot(ctx, params)
}

func (s *ScreenshotService) ListScreenshotsByTrade(ctx context.Context, tradeID int64) ([]db.BacktestScreenshot, error) {
	return s.screenshotRepo.ListScreenshotsByTrade(ctx, tradeID)
}

func (s *ScreenshotService) DeleteScreenshot(ctx context.Context, id int64) error {
	return s.screenshotRepo.DeleteScreenshot(ctx, id)
}
