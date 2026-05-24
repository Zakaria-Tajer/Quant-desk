package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type StatsService struct {
	statsRepo *repository.StatsRepository
}

func NewStatsService(statsRepo *repository.StatsRepository) *StatsService {
	return &StatsService{statsRepo: statsRepo}
}

func (s *StatsService) GetOutcomeSummary(ctx context.Context) (db.GetOutcomeSummaryRow, error) {
	return s.statsRepo.GetOutcomeSummary(ctx)
}

func (s *StatsService) GetWinRateByLevelType(ctx context.Context) ([]db.GetWinRateByLevelTypeRow, error) {
	return s.statsRepo.GetWinRateByLevelType(ctx)
}

func (s *StatsService) GetWinRateByRegime(ctx context.Context) ([]db.GetWinRateByRegimeRow, error) {
	return s.statsRepo.GetWinRateByRegime(ctx)
}

func (s *StatsService) GetWinRateByVelocitySignal(ctx context.Context) ([]db.GetWinRateByVelocitySignalRow, error) {
	return s.statsRepo.GetWinRateByVelocitySignal(ctx)
}

func (s *StatsService) GetWinRateByBias(ctx context.Context) ([]db.GetWinRateByBiasRow, error) {
	return s.statsRepo.GetWinRateByBias(ctx)
}

func (s *StatsService) GetWinRateBySymbol(ctx context.Context) ([]db.GetWinRateBySymbolRow, error) {
	return s.statsRepo.GetWinRateBySymbol(ctx)
}

func (s *StatsService) GetBestPerformingZones(ctx context.Context) ([]db.GetBestPerformingZonesRow, error) {
	return s.statsRepo.GetBestPerformingZones(ctx)
}

func (s *StatsService) GetWorstPerformingZones(ctx context.Context) ([]db.GetWorstPerformingZonesRow, error) {
	return s.statsRepo.GetWorstPerformingZones(ctx)
}

func (s *StatsService) GetMAEMFEByLevelType(ctx context.Context) ([]db.GetMAEMFEByLevelTypeRow, error) {
	return s.statsRepo.GetMAEMFEByLevelType(ctx)
}

func (s *StatsService) GetPnLByDay(ctx context.Context, symbol string) ([]db.GetPnLByDayRow, error) {
	return s.statsRepo.GetPnLByDay(ctx, symbol)
}

func (s *StatsService) GetPnLCumulative(ctx context.Context, symbol string) ([]db.GetPnLCumulativeRow, error) {
	return s.statsRepo.GetPnLCumulative(ctx, symbol)
}

func (s *StatsService) GetRRDistribution(ctx context.Context) ([]db.GetRRDistributionRow, error) {
	return s.statsRepo.GetRRDistribution(ctx)
}

func (s *StatsService) GetLevelTypeRegimeCrossTab(ctx context.Context) ([]db.GetLevelTypeRegimeCrossTabRow, error) {
	return s.statsRepo.GetLevelTypeRegimeCrossTab(ctx)
}
