package handler

import (
	"net/http"
	"strconv"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services/trade"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// FIX BUG 9: New handler wiring POST /backtest/trades/:id/levels
// and GET /backtest/trades/:id/levels — both were called by the frontend
// but no handler existed.

type LevelContextHandler struct {
	svc *trade.LevelContextService
}

func NewLevelContextHandler(svc *trade.LevelContextService) *LevelContextHandler {
	return &LevelContextHandler{svc: svc}
}

type addLevelContextRequest struct {
	Strike         *float64 `json:"strike"`
	ZoneType       string   `json:"zone_type"`
	GexValue       *float64 `json:"gex_value"`
	DexValue       *float64 `json:"dex_value"`
	IsAboveSpot    *bool    `json:"is_above_spot"`
	DistPct        *float64 `json:"dist_pct"`
	VelocitySignal *string  `json:"velocity_signal"`
}

func (h *LevelContextHandler) AddLevelContext(c *gin.Context) {
	tradeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	var req addLevelContextRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.ZoneType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "zone_type is required"})
		return
	}

	params := repository.CreateLevelContextParams{
		TradeID:  tradeID,
		ZoneType: req.ZoneType,
	}

	if req.Strike != nil {
		params.Strike = pgtype.Numeric{Valid: true}
		params.Strike.Scan(*req.Strike)
	}
	if req.GexValue != nil {
		params.GexValue = pgtype.Numeric{Valid: true}
		params.GexValue.Scan(*req.GexValue)
	}
	if req.DexValue != nil {
		params.DexValue = pgtype.Numeric{Valid: true}
		params.DexValue.Scan(*req.DexValue)
	}
	if req.IsAboveSpot != nil {
		params.IsAboveSpot = pgtype.Bool{Bool: *req.IsAboveSpot, Valid: true}
	}
	if req.DistPct != nil {
		params.DistPct = pgtype.Numeric{Valid: true}
		params.DistPct.Scan(*req.DistPct)
	}
	if req.VelocitySignal != nil {
		params.VelocitySignal = pgtype.Text{String: *req.VelocitySignal, Valid: true}
	}

	level, err := h.svc.CreateLevelContext(c.Request.Context(), params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, level)
}

func (h *LevelContextHandler) ListLevelContext(c *gin.Context) {
	tradeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	levels, err := h.svc.ListLevelContextByTrade(c.Request.Context(), tradeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, levels)
}
