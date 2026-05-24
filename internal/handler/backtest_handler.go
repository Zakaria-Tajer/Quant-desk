package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services/trade"
	"zakaria-tajer/rulex-market-analytics/utils"

	"github.com/gin-gonic/gin"
)


type BacktestHandler struct {
	snapshotSvc *trade.SnapshotService
	tradeSvc    *trade.TradeService
}

func NewBacktestHandler(snapshotSvc *trade.SnapshotService, tradeSvc *trade.TradeService) *BacktestHandler {
	return &BacktestHandler{snapshotSvc: snapshotSvc, tradeSvc: tradeSvc}
}

type CreateSnapshotRequest struct {
	Instrument   string  `json:"instrument" binding:"required"`
	Symbol       string  `json:"symbol" binding:"required"`
	SpotPrice    float64 `json:"spot_price"`
	TotalGex     float64 `json:"total_gex"`
	TotalDex     float64 `json:"total_dex"`
	ZeroGamma    float64 `json:"zero_gamma"`
	Regime       string  `json:"regime"`
	DdUpper      float64 `json:"dd_upper"`
	DdLower      float64 `json:"dd_lower"`
	PutCallRatio float64 `json:"put_call_ratio"`
	RiskState    string  `json:"risk_state"`
	RawJson      json.RawMessage `json:"raw_json" binding:"required"`
}

func (h *BacktestHandler) CreateSnapshot(c *gin.Context) {
	var req CreateSnapshotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	converterNumeric := utils.FloatToNumeric
	converterString := utils.StringToText

	snapshot, err := h.snapshotSvc.CreateSnapshot(context.Background(), repository.CreateSnapshotParams{
		Instrument:   req.Instrument,
		Symbol:       req.Symbol,
		SpotPrice:    converterNumeric(req.SpotPrice),
		TotalGex:     converterNumeric(req.TotalGex),
		TotalDex:     converterNumeric(req.TotalDex),
		ZeroGamma:    converterNumeric(req.ZeroGamma),
		Regime:       converterString(req.Regime),
		DdUpper:      converterNumeric(req.DdUpper),
		DdLower:      converterNumeric(req.DdLower),
		PutCallRatio: converterNumeric(req.PutCallRatio),
		RiskState:    converterString(req.RiskState),
		RawJson:      req.RawJson,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, snapshot)
}

// GET /api/backtest/snapshots?symbol=ES          → date groups
// GET /api/backtest/snapshots?symbol=ES&date=2026-05-01 → snapshots on that day
func (h *BacktestHandler) ListSnapshots(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol query param required"})
		return
	}

	dateStr := c.Query("date")
	if dateStr == "" {
		groups, err := h.snapshotSvc.ListSnapshotDates(context.Background(), symbol)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if groups == nil {
			groups = []repository.SnapshotDateGroup{}
		}
		c.JSON(http.StatusOK, groups)
		return
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date must be YYYY-MM-DD"})
		return
	}

	snapshots, err := h.snapshotSvc.ListSnapshotsByDate(context.Background(), symbol, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if snapshots == nil {
		snapshots = []db.Snapshot{}
	}
	c.JSON(http.StatusOK, snapshots)
}

// GET /api/backtest/snapshots/:id
func (h *BacktestHandler) GetSnapshot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid snapshot id"})
		return
	}
	snap, err := h.snapshotSvc.GetSnapshot(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "snapshot not found"})
		return
	}
	c.JSON(http.StatusOK, snap)
}

// DELETE /api/backtest/snapshots/:id
func (h *BacktestHandler) DeleteSnapshot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid snapshot id"})
		return
	}

	if err := h.snapshotSvc.DeleteSnapshot(context.Background(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": true, "id": id})
}
