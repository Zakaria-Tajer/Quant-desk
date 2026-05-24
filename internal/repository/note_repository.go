package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"
)

type NoteRepository struct {
	queries *db.Queries
}

func NewNoteRepository(dbConn db.DBTX) *NoteRepository {
	return &NoteRepository{
		queries: db.New(dbConn),
	}
}

type CreateNoteParams struct {
	TradeID int64
	Stage   string
	Body    string
}

func (r *NoteRepository) CreateNote(ctx context.Context, params CreateNoteParams) (db.BacktestNote, error) {
	return r.queries.CreateNote(ctx, db.CreateNoteParams{
		TradeID: params.TradeID,
		Stage:   params.Stage,
		Body:    params.Body,
	})
}

func (r *NoteRepository) ListNotesByTrade(ctx context.Context, tradeID int64) ([]db.BacktestNote, error) {
	return r.queries.ListNotesByTrade(ctx, tradeID)
}

func (r *NoteRepository) DeleteNote(ctx context.Context, id int64) error {
	return r.queries.DeleteNote(ctx, id)
}

func (r *NoteRepository) DeleteNotesByTrade(ctx context.Context, tradeID int64) error {
	return r.queries.DeleteNotesByTrade(ctx, tradeID)
}
