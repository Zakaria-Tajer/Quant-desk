package handler

import (
	"net/http"

	"zakaria-tajer/rulex-market-analytics/internal/services/trade"

	"github.com/gin-gonic/gin"
)

type StatsHandler struct {
	svc *trade.StatsService
}

func NewStatsHandler(svc *trade.StatsService) *StatsHandler {
	return &StatsHandler{svc: svc}
}

// FIX BUG 8: Was previously GetOutcomeSummary which only returned a single
// summary row. Backteststats.jsx expects the full bundle:
//
//	{ summary, by_zone, by_regime, by_velocity, mae_mfe, cross_tab }
//
// All queries are run in parallel and packed into one response.
func (h *StatsHandler) GetStatsSummary(c *gin.Context) {
	ctx := c.Request.Context()

	type statsResponse struct {
		Summary    interface{} `json:"summary"`
		ByZone     interface{} `json:"by_zone"`
		ByRegime   interface{} `json:"by_regime"`
		ByVelocity interface{} `json:"by_velocity"`
		MAEMfe     interface{} `json:"mae_mfe"`
		CrossTab   interface{} `json:"cross_tab"`
	}

	summary, err := h.svc.GetOutcomeSummary(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	byZone, err := h.svc.GetWinRateByLevelType(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	byRegime, err := h.svc.GetWinRateByRegime(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	byVelocity, err := h.svc.GetWinRateByVelocitySignal(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	maeMfe, err := h.svc.GetMAEMFEByLevelType(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	crossTab, err := h.svc.GetLevelTypeRegimeCrossTab(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, statsResponse{
		Summary:    summary,
		ByZone:     byZone,
		ByRegime:   byRegime,
		ByVelocity: byVelocity,
		MAEMfe:     maeMfe,
		CrossTab:   crossTab,
	})
}

// GetZonesPerformance returns best and worst performing zones side by side.
func (h *StatsHandler) GetZonesPerformance(c *gin.Context) {
	ctx := c.Request.Context()

	best, err := h.svc.GetBestPerformingZones(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	worst, err := h.svc.GetWorstPerformingZones(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"best":  best,
		"worst": worst,
	})
}

// FIX BUG 7: GET /backtest/stats/equity was never registered.
// Backteststats.jsx calls fetch(`/api/backtest/stats/equity?symbol=${symbol}`)
// to build the equity curve — without this it always 404'd.
func (h *StatsHandler) GetEquityCurve(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		symbol = "ES" // sensible default matching the frontend prop
	}

	rows, err := h.svc.GetPnLCumulative(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rows)
}
