package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"
)

type InstrumentConfigRepository struct {
	queries *db.Queries
}

func NewInstrumentConfigRepository(dbConn db.DBTX) *InstrumentConfigRepository {
	return &InstrumentConfigRepository{queries: db.New(dbConn)}
}

func (r *InstrumentConfigRepository) List(ctx context.Context) ([]db.InstrumentConfig, error) {
	return r.queries.ListInstrumentConfigs(ctx)
}

func (r *InstrumentConfigRepository) Get(ctx context.Context, id int64) (db.InstrumentConfig, error) {
	return r.queries.GetInstrumentConfig(ctx, id)
}

func (r *InstrumentConfigRepository) Create(ctx context.Context, p db.CreateInstrumentConfigParams) (db.InstrumentConfig, error) {
	return r.queries.CreateInstrumentConfig(ctx, p)
}

func (r *InstrumentConfigRepository) Update(ctx context.Context, p db.UpdateInstrumentConfigParams) (db.InstrumentConfig, error) {
	return r.queries.UpdateInstrumentConfig(ctx, p)
}

func (r *InstrumentConfigRepository) Delete(ctx context.Context, id int64) error {
	return r.queries.DeleteInstrumentConfig(ctx, id)
}
