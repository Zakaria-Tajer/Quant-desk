package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
)

type SessionOpenHandler struct {
	repo       *repository.SessionOpenRepository
	weeklyRepo *repository.WeeklyOpenStatsRepository
}

func NewSessionOpenHandler(repo *repository.SessionOpenRepository, weeklyRepo *repository.WeeklyOpenStatsRepository) *SessionOpenHandler {
	return &SessionOpenHandler{repo: repo, weeklyRepo: weeklyRepo}
}

// GET /api/session-open/records?symbol=ES&limit=50&offset=0
func (h *SessionOpenHandler) ListRecords(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}

	limit := int32(50)
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = int32(v)
		}
	}
	offset := int32(0)
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = int32(v)
		}
	}

	records, err := h.repo.List(c.Request.Context(), symbol, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, records)
}

// GET /api/session-open/stats?symbol=ES
func (h *SessionOpenHandler) GetStats(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}

	stats, err := h.repo.Stats(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	mhpTotal := stats.MhpOpenedAbove + stats.MhpOpenedBelow + stats.MhpOpenedAt
	whpTotal := stats.WhpOpenedAbove + stats.WhpOpenedBelow + stats.WhpOpenedAt

	mhpCrossedPct := 0.0
	if mhpTotal > 0 {
		mhpCrossedPct = float64(stats.MhpCrossedCount) / float64(mhpTotal) * 100
	}
	whpCrossedPct := 0.0
	if whpTotal > 0 {
		whpCrossedPct = float64(stats.WhpCrossedCount) / float64(whpTotal) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"symbol":     symbol,
		"total_days": stats.TotalDays,
		"mhp": gin.H{
			"opened_above":       stats.MhpOpenedAbove,
			"opened_below":       stats.MhpOpenedBelow,
			"opened_at":          stats.MhpOpenedAt,
			"crossed_back":       stats.MhpCrossedCount,
			"crossed_back_pct":   mhpCrossedPct,
			"avg_crossed_minutes": stats.MhpAvgCrossedMinutes,
		},
		"whp": gin.H{
			"opened_above":       stats.WhpOpenedAbove,
			"opened_below":       stats.WhpOpenedBelow,
			"opened_at":          stats.WhpOpenedAt,
			"crossed_back":       stats.WhpCrossedCount,
			"crossed_back_pct":   whpCrossedPct,
			"avg_crossed_minutes": stats.WhpAvgCrossedMinutes,
		},
	})
}

// GET /api/session-open/weekly?symbol=ES&limit=20&offset=0
func (h *SessionOpenHandler) ListWeeklyStats(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}

	limit := int32(20)
	if l := c.Query("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = int32(v)
		}
	}
	offset := int32(0)
	if o := c.Query("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = int32(v)
		}
	}

	rows, err := h.weeklyRepo.List(c.Request.Context(), symbol, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// GET /api/session-open/weekly/latest?symbol=ES
func (h *SessionOpenHandler) GetLatestWeeklyStats(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}

	row, err := h.weeklyRepo.GetLatest(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no weekly stats found"})
		return
	}
	c.JSON(http.StatusOK, row)
}
