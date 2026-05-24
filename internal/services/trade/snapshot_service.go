package trade

import (
	"context"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type SnapshotService struct {
	snapshotRepo *repository.SnapshotRepository
}

func NewSnapshotService(snapshot *repository.SnapshotRepository) *SnapshotService {
	return &SnapshotService{snapshotRepo: snapshot}
}

func (s *SnapshotService) CreateSnapshot(ctx context.Context, params repository.CreateSnapshotParams) (db.Snapshot, error) {
	return s.snapshotRepo.CreateSnapshot(ctx, params)
}

func (s *SnapshotService) GetSnapshot(ctx context.Context, id int64) (db.Snapshot, error) {
	return s.snapshotRepo.GetSnapshot(ctx, id)
}

func (s *SnapshotService) DeleteSnapshot(ctx context.Context, id int64) error {
	return s.snapshotRepo.DeleteSnapshot(ctx, id)
}

func (s *SnapshotService) GetLatestSnapshotBySymbol(ctx context.Context, symbol string) (db.Snapshot, error) {
	return s.snapshotRepo.GetLatestSnapshotBySymbol(ctx, symbol)
}

func (s *SnapshotService) ListSnapshotsBySymbol(ctx context.Context, symbol string, limit, offset int32) ([]db.Snapshot, error) {
	return s.snapshotRepo.ListSnapshotsBySymbol(ctx, symbol, limit, offset)
}

func (s *SnapshotService) ListSnapshotDates(ctx context.Context, symbol string) ([]repository.SnapshotDateGroup, error) {
	return s.snapshotRepo.ListSnapshotDates(ctx, symbol)
}

func (s *SnapshotService) ListSnapshotsByDate(ctx context.Context, symbol string, date time.Time) ([]db.Snapshot, error) {
	return s.snapshotRepo.ListSnapshotsByDate(ctx, symbol, date)
}
