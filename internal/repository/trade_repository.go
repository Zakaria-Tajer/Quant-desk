package repository

import (
	"context"
	"zakaria-tajer/rulex-market-analytics/internal/db"

	"github.com/jackc/pgx/v5/pgtype"
)

type TradeRepository struct {
	queries *db.Queries
}

func NewTradeRepository(dbConn db.DBTX) *TradeRepository {
	return &TradeRepository{
		queries: db.New(dbConn),
	}
}

type CreateTradeParams struct {
	SnapshotID       pgtype.Int8
	Instrument       string
	Symbol           string
	LevelType        string
	Bias             string
	LevelPrice       pgtype.Numeric
	EntryPrice       pgtype.Numeric
	StopPrice        pgtype.Numeric
	TargetPrice      pgtype.Numeric
	PlannedRR        pgtype.Numeric
	LevelGex         pgtype.Numeric
	LevelDex         pgtype.Numeric
	Regime           pgtype.Text
	ZeroGammaAtEntry pgtype.Numeric
	TotalGexAtEntry  pgtype.Numeric
	TotalDexAtEntry  pgtype.Numeric
	VelocitySignal   pgtype.Text
	DteAtEntry       pgtype.Int4
}

func (r *TradeRepository) CreateTrade(ctx context.Context, params CreateTradeParams) (db.BacktestTrade, error) {
	return r.queries.CreateTrade(ctx, db.CreateTradeParams{
		SnapshotID:       params.SnapshotID,
		Instrument:       params.Instrument,
		Symbol:           params.Symbol,
		LevelType:        params.LevelType,
		Bias:             params.Bias,
		LevelPrice:       params.LevelPrice,
		EntryPrice:       params.EntryPrice,
		StopPrice:        params.StopPrice,
		TargetPrice:      params.TargetPrice,
		PlannedRr:        params.PlannedRR,
		LevelGex:         params.LevelGex,
		LevelDex:         params.LevelDex,
		Regime:           params.Regime,
		ZeroGammaAtEntry: params.ZeroGammaAtEntry,
		TotalGexAtEntry:  params.TotalGexAtEntry,
		TotalDexAtEntry:  params.TotalDexAtEntry,
		VelocitySignal:   params.VelocitySignal,
		DteAtEntry:       params.DteAtEntry,
	})
}

func (r *TradeRepository) GetTrade(ctx context.Context, id int64) (db.BacktestTrade, error) {
	return r.queries.GetTrade(ctx, id)
}

func (r *TradeRepository) GetTradeWithDetails(ctx context.Context, id int64) (db.GetTradeWithDetailsRow, error) {
	return r.queries.GetTradeWithDetails(ctx, id)
}

func (r *TradeRepository) ListOpenTrades(ctx context.Context) ([]db.BacktestTrade, error) {
	return r.queries.ListOpenTrades(ctx)
}

// Individual list methods return their exact sqlc-generated row types.
// These are used directly when the handler needs a specific query.

func (r *TradeRepository) ListTradesBySymbol(ctx context.Context, symbol string, limit, offset int32) ([]db.ListTradesBySymbolRow, error) {
	return r.queries.ListTradesBySymbol(ctx, db.ListTradesBySymbolParams{
		Symbol: symbol,
		Limit:  limit,
		Offset: offset,
	})
}

func (r *TradeRepository) ListTradesByStatus(ctx context.Context, status string, limit, offset int32) ([]db.ListTradesByStatusRow, error) {
	return r.queries.ListTradesByStatus(ctx, db.ListTradesByStatusParams{
		Status: status,
		Limit:  limit,
		Offset: offset,
	})
}

func (r *TradeRepository) ListTradesByStatusAndSymbol(ctx context.Context, status, symbol string, limit, offset int32) ([]db.ListTradesByStatusAndSymbolRow, error) {
	return r.queries.ListTradesByStatusAndSymbol(ctx, db.ListTradesByStatusAndSymbolParams{
		Status: status,
		Symbol: symbol,
		Limit:  limit,
		Offset: offset,
	})
}

func (r *TradeRepository) ListAllTrades(ctx context.Context, limit, offset int32) ([]db.ListAllTradesRow, error) {
	return r.queries.ListAllTrades(ctx, db.ListAllTradesParams{
		Limit:  limit,
		Offset: offset,
	})
}

// ListTrades is the unified method called by the HTTP handler.
// It dispatches to the right query based on which filters are set and
// returns []any so the handler can JSON-encode without caring about the
// specific sqlc row type — all four variants have the same JSON shape
// because they SELECT the same columns.
func (r *TradeRepository) ListTrades(ctx context.Context, status *string, symbol *string, limit, offset int32) ([]any, error) {
	if status != nil && symbol != nil {
		rows, err := r.queries.ListTradesByStatusAndSymbol(ctx, db.ListTradesByStatusAndSymbolParams{
			Status: *status,
			Symbol: *symbol,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		out := make([]any, len(rows))
		for i, v := range rows {
			out[i] = v
		}
		return out, nil
	}
	if status != nil {
		rows, err := r.queries.ListTradesByStatus(ctx, db.ListTradesByStatusParams{
			Status: *status,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		out := make([]any, len(rows))
		for i, v := range rows {
			out[i] = v
		}
		return out, nil
	}
	if symbol != nil {
		rows, err := r.queries.ListTradesBySymbol(ctx, db.ListTradesBySymbolParams{
			Symbol: *symbol,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return nil, err
		}
		out := make([]any, len(rows))
		for i, v := range rows {
			out[i] = v
		}
		return out, nil
	}
	// No filters — all trades paginated
	rows, err := r.queries.ListAllTrades(ctx, db.ListAllTradesParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]any, len(rows))
	for i, v := range rows {
		out[i] = v
	}
	return out, nil
}

func (r *TradeRepository) UpdateTradeStatus(ctx context.Context, id int64, status string) (db.BacktestTrade, error) {
	return r.queries.UpdateTradeStatus(ctx, db.UpdateTradeStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *TradeRepository) CloseTrade(ctx context.Context, id int64) (db.BacktestTrade, error) {
	return r.queries.CloseTrade(ctx, id)
}

func (r *TradeRepository) CancelTrade(ctx context.Context, id int64) (db.BacktestTrade, error) {
	return r.queries.CancelTrade(ctx, id)
}
