package services

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type InstrumentConfigService struct {
	repo *repository.InstrumentConfigRepository
}

func NewInstrumentConfigService(repo *repository.InstrumentConfigRepository) *InstrumentConfigService {
	return &InstrumentConfigService{repo: repo}
}

func (s *InstrumentConfigService) List(ctx context.Context) ([]db.InstrumentConfig, error) {
	return s.repo.List(ctx)
}

func (s *InstrumentConfigService) Get(ctx context.Context, id int64) (db.InstrumentConfig, error) {
	return s.repo.Get(ctx, id)
}

func (s *InstrumentConfigService) Create(ctx context.Context, p db.CreateInstrumentConfigParams) (db.InstrumentConfig, error) {
	return s.repo.Create(ctx, p)
}

func (s *InstrumentConfigService) Update(ctx context.Context, p db.UpdateInstrumentConfigParams) (db.InstrumentConfig, error) {
	return s.repo.Update(ctx, p)
}

func (s *InstrumentConfigService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
