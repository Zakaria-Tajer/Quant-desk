package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TradeNewsRepository struct {
	pool *pgxpool.Pool
}

func NewTradeNewsRepository(pool *pgxpool.Pool) *TradeNewsRepository {
	return &TradeNewsRepository{pool: pool}
}

type TradeNewsItem struct {
	ID            int64      `json:"id"`
	Headline      string     `json:"headline"`
	Source        string     `json:"source"`
	Currency      string     `json:"currency"`
	Impact        string     `json:"impact"`
	ActualValue   string     `json:"actual_value"`
	ForecastValue string     `json:"forecast_value"`
	PreviousValue string     `json:"previous_value"`
	EventAt       *time.Time `json:"event_at"`
	NewsDate      time.Time  `json:"news_date"`
	CreatedAt     time.Time  `json:"created_at"`
}

type UpsertTradeNewsParams struct {
	Headline      string
	Source        string
	Currency      string
	Impact        string
	ActualValue   string
	ForecastValue string
	PreviousValue string
	EventAt       *time.Time
	NewsDate      *time.Time
}

func (r *TradeNewsRepository) List(ctx context.Context, limit int32) ([]TradeNewsItem, error) {
	if limit <= 0 {
		limit = 200
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, headline, COALESCE(source, ''), COALESCE(currency, ''), COALESCE(impact, ''),
		       COALESCE(actual_value, ''), COALESCE(forecast_value, ''), COALESCE(previous_value, ''),
		       event_at, news_date, created_at
		FROM backtest_news
		ORDER BY news_date DESC, created_at DESC, id DESC
		LIMIT $1
	`, limit)
	if err != nil {
		if isUndefinedTableError(err) {
			return []TradeNewsItem{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	items := make([]TradeNewsItem, 0)
	for rows.Next() {
		var item TradeNewsItem
		var eventAt *time.Time
		if err := rows.Scan(
			&item.ID,
			&item.Headline,
			&item.Source,
			&item.Currency,
			&item.Impact,
			&item.ActualValue,
			&item.ForecastValue,
			&item.PreviousValue,
			&eventAt,
			&item.NewsDate,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.EventAt = eventAt
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *TradeNewsRepository) Upsert(ctx context.Context, params UpsertTradeNewsParams) (TradeNewsItem, error) {
	headline := strings.TrimSpace(params.Headline)
	source := strings.TrimSpace(params.Source)
	currency := strings.ToUpper(strings.TrimSpace(params.Currency))
	impact := strings.ToLower(strings.TrimSpace(params.Impact))
	actualValue := strings.TrimSpace(params.ActualValue)
	forecastValue := strings.TrimSpace(params.ForecastValue)
	previousValue := strings.TrimSpace(params.PreviousValue)
	var newsDate time.Time
	if params.NewsDate != nil {
		newsDate = params.NewsDate.UTC()
	} else {
		now := time.Now().UTC()
		newsDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
	var eventAt any
	if params.EventAt != nil {
		eventAt = params.EventAt.UTC()
	} else {
		eventAt = nil
	}

	var item TradeNewsItem
	var eventAtRow *time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO backtest_news (
			headline, source, currency, impact, actual_value, forecast_value, previous_value, event_at, news_date
		)
		VALUES (
			$1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, ''), NULLIF($7, ''), $8, $9::date
		)
		ON CONFLICT (headline, news_date, currency)
		DO UPDATE SET
			source = COALESCE(EXCLUDED.source, backtest_news.source),
			impact = COALESCE(EXCLUDED.impact, backtest_news.impact),
			actual_value = COALESCE(EXCLUDED.actual_value, backtest_news.actual_value),
			forecast_value = COALESCE(EXCLUDED.forecast_value, backtest_news.forecast_value),
			previous_value = COALESCE(EXCLUDED.previous_value, backtest_news.previous_value),
			event_at = COALESCE(EXCLUDED.event_at, backtest_news.event_at)
		RETURNING id, headline, COALESCE(source, ''), COALESCE(currency, ''), COALESCE(impact, ''),
		          COALESCE(actual_value, ''), COALESCE(forecast_value, ''), COALESCE(previous_value, ''),
		          event_at, news_date, created_at
	`, headline, source, currency, impact, actualValue, forecastValue, previousValue, eventAt, newsDate).Scan(
		&item.ID,
		&item.Headline,
		&item.Source,
		&item.Currency,
		&item.Impact,
		&item.ActualValue,
		&item.ForecastValue,
		&item.PreviousValue,
		&eventAtRow,
		&item.NewsDate,
		&item.CreatedAt,
	)
	item.EventAt = eventAtRow
	return item, err
}

func (r *TradeNewsRepository) ReplaceTradeNews(ctx context.Context, tradeID int64, newsIDs []int64) error {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM backtest_trade_news WHERE trade_id = $1`, tradeID); err != nil {
		return err
	}

	for _, newsID := range newsIDs {
		if newsID <= 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO backtest_trade_news (trade_id, news_id)
			VALUES ($1, $2)
			ON CONFLICT (trade_id, news_id) DO NOTHING
		`, tradeID, newsID); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *TradeNewsRepository) ListByTrade(ctx context.Context, tradeID int64) ([]TradeNewsItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT n.id, n.headline, COALESCE(n.source, ''), COALESCE(n.currency, ''), COALESCE(n.impact, ''),
		       COALESCE(n.actual_value, ''), COALESCE(n.forecast_value, ''), COALESCE(n.previous_value, ''),
		       n.event_at, n.news_date, n.created_at
		FROM backtest_trade_news t
		JOIN backtest_news n ON n.id = t.news_id
		WHERE t.trade_id = $1
		ORDER BY n.news_date DESC, n.created_at DESC, n.id DESC
	`, tradeID)
	if err != nil {
		if isUndefinedTableError(err) {
			return []TradeNewsItem{}, nil
		}
		return nil, err
	}
	defer rows.Close()

	items := make([]TradeNewsItem, 0)
	for rows.Next() {
		var item TradeNewsItem
		var eventAt *time.Time
		if err := rows.Scan(
			&item.ID,
			&item.Headline,
			&item.Source,
			&item.Currency,
			&item.Impact,
			&item.ActualValue,
			&item.ForecastValue,
			&item.PreviousValue,
			&eventAt,
			&item.NewsDate,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		item.EventAt = eventAt
		items = append(items, item)
	}
	return items, rows.Err()
}

func isUndefinedTableError(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "42P01"
}
