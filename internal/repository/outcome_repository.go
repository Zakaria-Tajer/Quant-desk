package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

type OutcomeRepository struct {
	queries *db.Queries
}

func NewOutcomeRepository(dbConn db.DBTX) *OutcomeRepository {
	return &OutcomeRepository{
		queries: db.New(dbConn),
	}
}

type CreateOutcomeParams struct {
	TradeID      int64
	ExitPrice    pgtype.Numeric
	ExitAt       pgtype.Timestamptz
	Outcome      string
	ActualPnl    pgtype.Numeric
	ActualTicks  pgtype.Numeric
	ActualRR     pgtype.Numeric
	Mae          pgtype.Numeric
	Mfe          pgtype.Numeric
	WhatHappened pgtype.Text
}

func (r *OutcomeRepository) CreateOutcome(ctx context.Context, params CreateOutcomeParams) (db.BacktestOutcome, error) {
	return r.queries.CreateOutcome(ctx, db.CreateOutcomeParams{
		TradeID:      params.TradeID,
		ExitPrice:    params.ExitPrice,
		ExitAt:       params.ExitAt,
		Outcome:      params.Outcome,
		ActualPnl:    params.ActualPnl,
		ActualTicks:  params.ActualTicks,
		ActualRr:     params.ActualRR,
		Mae:          params.Mae,
		Mfe:          params.Mfe,
		WhatHappened: params.WhatHappened,
	})
}
