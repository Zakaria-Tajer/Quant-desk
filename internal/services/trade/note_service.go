package trade

import (
	"context"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type NoteService struct {
	noteRepo *repository.NoteRepository
}

func NewNoteService(noteRepo *repository.NoteRepository) *NoteService {
	return &NoteService{noteRepo: noteRepo}
}

func (s *NoteService) CreateNotes(ctx context.Context, note repository.CreateNoteParams) (db.BacktestNote, error) {
	return s.noteRepo.CreateNote(ctx, note)
}

func (s *NoteService) ListNotesByTrade(ctx context.Context, tradeID int64) ([]db.BacktestNote, error) {
	return s.noteRepo.ListNotesByTrade(ctx, tradeID)
}

func (s *NoteService) DeleteNote(ctx context.Context, id int64) error {
	return s.noteRepo.DeleteNote(ctx, id)
}
