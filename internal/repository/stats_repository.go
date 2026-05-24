package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"
)

type StatsRepository struct {
	queries *db.Queries
}

func NewStatsRepository(dbConn db.DBTX) *StatsRepository {
	return &StatsRepository{
		queries: db.New(dbConn),
	}
}

func (r *StatsRepository) GetOutcomeSummary(ctx context.Context) (db.GetOutcomeSummaryRow, error) {
	return r.queries.GetOutcomeSummary(ctx)
}

func (r *StatsRepository) GetWinRateByLevelType(ctx context.Context) ([]db.GetWinRateByLevelTypeRow, error) {
	return r.queries.GetWinRateByLevelType(ctx)
}

func (r *StatsRepository) GetWinRateByRegime(ctx context.Context) ([]db.GetWinRateByRegimeRow, error) {
	return r.queries.GetWinRateByRegime(ctx)
}

func (r *StatsRepository) GetWinRateByVelocitySignal(ctx context.Context) ([]db.GetWinRateByVelocitySignalRow, error) {
	return r.queries.GetWinRateByVelocitySignal(ctx)
}

func (r *StatsRepository) GetWinRateByBias(ctx context.Context) ([]db.GetWinRateByBiasRow, error) {
	return r.queries.GetWinRateByBias(ctx)
}

func (r *StatsRepository) GetWinRateBySymbol(ctx context.Context) ([]db.GetWinRateBySymbolRow, error) {
	return r.queries.GetWinRateBySymbol(ctx)
}

func (r *StatsRepository) GetBestPerformingZones(ctx context.Context) ([]db.GetBestPerformingZonesRow, error) {
	return r.queries.GetBestPerformingZones(ctx)
}

func (r *StatsRepository) GetWorstPerformingZones(ctx context.Context) ([]db.GetWorstPerformingZonesRow, error) {
	return r.queries.GetWorstPerformingZones(ctx)
}

func (r *StatsRepository) GetMAEMFEByLevelType(ctx context.Context) ([]db.GetMAEMFEByLevelTypeRow, error) {
	return r.queries.GetMAEMFEByLevelType(ctx)
}

func (r *StatsRepository) GetPnLByDay(ctx context.Context, symbol string) ([]db.GetPnLByDayRow, error) {
	return r.queries.GetPnLByDay(ctx, symbol)
}

func (r *StatsRepository) GetPnLCumulative(ctx context.Context, symbol string) ([]db.GetPnLCumulativeRow, error) {
	return r.queries.GetPnLCumulative(ctx, symbol)
}

func (r *StatsRepository) GetRRDistribution(ctx context.Context) ([]db.GetRRDistributionRow, error) {
	return r.queries.GetRRDistribution(ctx)
}

func (r *StatsRepository) GetLevelTypeRegimeCrossTab(ctx context.Context) ([]db.GetLevelTypeRegimeCrossTabRow, error) {
	return r.queries.GetLevelTypeRegimeCrossTab(ctx)
}
