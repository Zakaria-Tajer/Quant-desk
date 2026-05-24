package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/utils"
)

type SessionOpenRepository struct {
	queries *db.Queries
}

func NewSessionOpenRepository(dbConn db.DBTX) *SessionOpenRepository {
	return &SessionOpenRepository{queries: db.New(dbConn)}
}

type InsertSessionOpenParams struct {
	Symbol       string
	ConfigSymbol string
	SessionDate  pgtype.Date
	OpenPrice    float64
	SnapshotID   int64
	MHPStrike    float64
	OpenVsMHP    string
	MHPDistPts   float64
	WHPStrike    float64
	OpenVsWHP    string
	WHPDistPts   float64
}

func (r *SessionOpenRepository) Insert(ctx context.Context, p InsertSessionOpenParams) (db.SessionOpenContext, error) {
	return r.queries.InsertSessionOpen(ctx, db.InsertSessionOpenParams{
		Symbol:       p.Symbol,
		ConfigSymbol: p.ConfigSymbol,
		SessionDate:  p.SessionDate,
		OpenPrice:    utils.FloatToNumeric(p.OpenPrice),
		SnapshotID:   pgtype.Int8{Int64: p.SnapshotID, Valid: true},
		MhpStrike:    utils.FloatToNumeric(p.MHPStrike),
		OpenVsMhp:    p.OpenVsMHP,
		MhpDistPts:   utils.FloatToNumeric(p.MHPDistPts),
		WhpStrike:    utils.FloatToNumeric(p.WHPStrike),
		OpenVsWhp:    p.OpenVsWHP,
		WhpDistPts:   utils.FloatToNumeric(p.WHPDistPts),
	})
}

func (r *SessionOpenRepository) GetToday(ctx context.Context, symbol string) (db.SessionOpenContext, error) {
	return r.queries.GetSessionOpenToday(ctx, symbol)
}

func (r *SessionOpenRepository) List(ctx context.Context, symbol string, limit, offset int32) ([]db.SessionOpenContext, error) {
	return r.queries.ListSessionOpen(ctx, db.ListSessionOpenParams{
		Symbol: symbol,
		Limit:  limit,
		Offset: offset,
	})
}

type UpdateCrossedParams struct {
	ID                int64
	MHPCrossed        *bool
	MHPCrossedMinutes *int32
	WHPCrossed        *bool
	WHPCrossedMinutes *int32
}

func (r *SessionOpenRepository) UpdateCrossed(ctx context.Context, p UpdateCrossedParams) (db.SessionOpenContext, error) {
	arg := db.UpdateSessionOpenCrossedParams{ID: p.ID}
	if p.MHPCrossed != nil {
		arg.MhpCrossed = pgtype.Bool{Bool: *p.MHPCrossed, Valid: true}
	}
	if p.MHPCrossedMinutes != nil {
		arg.MhpCrossedMinutes = pgtype.Int4{Int32: *p.MHPCrossedMinutes, Valid: true}
	}
	if p.WHPCrossed != nil {
		arg.WhpCrossed = pgtype.Bool{Bool: *p.WHPCrossed, Valid: true}
	}
	if p.WHPCrossedMinutes != nil {
		arg.WhpCrossedMinutes = pgtype.Int4{Int32: *p.WHPCrossedMinutes, Valid: true}
	}
	return r.queries.UpdateSessionOpenCrossed(ctx, arg)
}

func (r *SessionOpenRepository) Finalize(ctx context.Context, symbol string) error {
	return r.queries.FinalizeSessionOpen(ctx, symbol)
}

func (r *SessionOpenRepository) Stats(ctx context.Context, symbol string) (db.GetSessionOpenStatsRow, error) {
	return r.queries.GetSessionOpenStats(ctx, symbol)
}
