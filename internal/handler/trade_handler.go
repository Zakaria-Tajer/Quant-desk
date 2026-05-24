package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services/trade"
	"zakaria-tajer/rulex-market-analytics/utils"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

type TradeHandler struct {
	tradeSvc     *trade.TradeService
	tradeNewsSvc *trade.TradeNewsService
}

func NewTradeHandler(tradeSvc *trade.TradeService, tradeNewsSvc *trade.TradeNewsService) *TradeHandler {
	return &TradeHandler{tradeSvc: tradeSvc, tradeNewsSvc: tradeNewsSvc}
}

type CreateTradeRequest struct {
	SnapshotID       *int64  `json:"snapshot_id"`
	Instrument       string  `json:"instrument" binding:"required"`
	Symbol           string  `json:"symbol" binding:"required"`
	LevelType        string  `json:"level_type" binding:"required"`
	Bias             string  `json:"bias" binding:"required"`
	LevelPrice       float64 `json:"level_price" binding:"required"`
	EntryPrice       float64 `json:"entry_price" binding:"required"`
	StopPrice        float64 `json:"stop_price" binding:"required"`
	TargetPrice      float64 `json:"target_price" binding:"required"`
	PlannedRR        float64 `json:"planned_rr"`
	LevelGex         float64 `json:"level_gex"`
	LevelDex         float64 `json:"level_dex"`
	Regime           string  `json:"regime"`
	ZeroGammaAtEntry float64 `json:"zero_gamma_at_entry"`
	TotalGexAtEntry  float64 `json:"total_gex_at_entry"`
	TotalDexAtEntry  float64 `json:"total_dex_at_entry"`
	VelocitySignal   string  `json:"velocity_signal"`
	DteAtEntry       int32   `json:"dte_at_entry"`
	NewsIDs          []int64 `json:"news_ids"`
}

func (t *TradeHandler) CreateTrade(c *gin.Context) {
	var req CreateTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var snapshotID pgtype.Int8
	if req.SnapshotID != nil {
		snapshotID = pgtype.Int8{Int64: *req.SnapshotID, Valid: true}
	}

	converterNumeric := utils.FloatToNumeric
	converterString := utils.StringToText

	trade, err := t.tradeSvc.CreateTrade(context.Background(), repository.CreateTradeParams{
		SnapshotID:       snapshotID,
		Instrument:       req.Instrument,
		Symbol:           req.Symbol,
		LevelType:        req.LevelType,
		Bias:             req.Bias,
		LevelPrice:       converterNumeric(req.LevelPrice),
		EntryPrice:       converterNumeric(req.EntryPrice),
		StopPrice:        converterNumeric(req.StopPrice),
		TargetPrice:      converterNumeric(req.TargetPrice),
		PlannedRR:        converterNumeric(req.PlannedRR),
		LevelGex:         converterNumeric(req.LevelGex),
		LevelDex:         converterNumeric(req.LevelDex),
		Regime:           converterString(req.Regime),
		ZeroGammaAtEntry: converterNumeric(req.ZeroGammaAtEntry),
		TotalGexAtEntry:  converterNumeric(req.TotalGexAtEntry),
		TotalDexAtEntry:  converterNumeric(req.TotalDexAtEntry),
		VelocitySignal:   converterString(req.VelocitySignal),
		DteAtEntry:       pgtype.Int4{Int32: req.DteAtEntry, Valid: req.DteAtEntry != 0},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if t.tradeNewsSvc != nil && len(req.NewsIDs) > 0 {
		if err := t.tradeNewsSvc.ReplaceTradeNews(context.Background(), trade.ID, req.NewsIDs); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusCreated, trade)
}

func (t *TradeHandler) ListTrades(c *gin.Context) {
	symbol := c.Query("symbol")
	status := c.Query("status")

	limit := int32(50)
	offset := int32(0)
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.ParseInt(l, 10, 32); err == nil && v > 0 {
			limit = int32(v)
		}
	}
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.ParseInt(o, 10, 32); err == nil && v >= 0 {
			offset = int32(v)
		}
	}

	var statusPtr, symbolPtr *string
	if status != "" {
		statusPtr = &status
	}
	if symbol != "" {
		symbolPtr = &symbol
	}

	trades, err := t.tradeSvc.ListTrades(context.Background(), statusPtr, symbolPtr, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trades)
}

func (t *TradeHandler) GetTrade(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	trade, err := t.tradeSvc.GetTradeWithDetails(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "trade not found"})
		return
	}

	c.JSON(http.StatusOK, trade)
}

type CloseTradeRequest struct {
	ExitPrice    float64 `json:"exit_price" binding:"required"`
	Outcome      string  `json:"outcome" binding:"required"`
	ActualPnl    float64 `json:"actual_pnl"`
	ActualTicks  float64 `json:"actual_ticks"`
	ActualRR     float64 `json:"actual_rr"`
	Mae          float64 `json:"mae"`
	Mfe          float64 `json:"mfe"`
	WhatHappened string  `json:"what_happened"`
}

func (t *TradeHandler) CloseTrade(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	var req CloseTradeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	converterNumeric := utils.FloatToNumeric
	converterString := utils.StringToText

	trade, outcome, err := t.tradeSvc.CloseTrade(context.Background(), id, repository.CreateOutcomeParams{
		TradeID:      id,
		ExitPrice:    converterNumeric(req.ExitPrice),
		ExitAt:       pgtype.Timestamptz{Time: time.Now(), Valid: true},
		Outcome:      req.Outcome,
		ActualPnl:    converterNumeric(req.ActualPnl),
		ActualTicks:  converterNumeric(req.ActualTicks),
		ActualRR:     converterNumeric(req.ActualRR),
		Mae:          converterNumeric(req.Mae),
		Mfe:          converterNumeric(req.Mfe),
		WhatHappened: converterString(req.WhatHappened),
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"trade": trade, "outcome": outcome})
}

func (t *TradeHandler) CancelTrade(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	trade, err := t.tradeSvc.CancelTrade(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, trade)
}
