package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/services/trade"

	"github.com/gin-gonic/gin"
)

type TradeNewsHandler struct {
	tradeNewsSvc *trade.TradeNewsService
}

func NewTradeNewsHandler(tradeNewsSvc *trade.TradeNewsService) *TradeNewsHandler {
	return &TradeNewsHandler{tradeNewsSvc: tradeNewsSvc}
}

type UpsertTradeNewsRequest struct {
	Headline      string `json:"headline" binding:"required"`
	Source        string `json:"source"`
	Currency      string `json:"currency"`
	Impact        string `json:"impact"`
	ActualValue   string `json:"actual_value"`
	ForecastValue string `json:"forecast_value"`
	PreviousValue string `json:"previous_value"`
	EventAt       string `json:"event_at"`
	NewsDate      string `json:"news_date"`
}

func (h *TradeNewsHandler) ListNews(c *gin.Context) {
	limit := int32(200)
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.ParseInt(raw, 10, 32); err == nil && parsed > 0 {
			limit = int32(parsed)
		}
	}

	items, err := h.tradeNewsSvc.List(context.Background(), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

func (h *TradeNewsHandler) UpsertNews(c *gin.Context) {
	var req UpsertTradeNewsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	headline := strings.TrimSpace(req.Headline)
	if headline == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "headline is required"})
		return
	}

	var newsDate *time.Time
	if strings.TrimSpace(req.NewsDate) != "" {
		parsed, err := time.Parse("2006-01-02", strings.TrimSpace(req.NewsDate))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "news_date must be YYYY-MM-DD"})
			return
		}
		newsDate = &parsed
	}

	var eventAt *time.Time
	if strings.TrimSpace(req.EventAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(req.EventAt))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "event_at must be RFC3339"})
			return
		}
		eventAt = &parsed
	}

	item, err := h.tradeNewsSvc.Upsert(
		context.Background(),
		headline,
		req.Source,
		req.Currency,
		req.Impact,
		req.ActualValue,
		req.ForecastValue,
		req.PreviousValue,
		eventAt,
		newsDate,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func (h *TradeNewsHandler) ListTradeNews(c *gin.Context) {
	tradeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	items, err := h.tradeNewsSvc.ListByTrade(context.Background(), tradeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}
