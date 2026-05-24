package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"time"

	"zakaria-tajer/rulex-market-analytics/internal/options/types"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services"
	tradeSvc "zakaria-tajer/rulex-market-analytics/internal/services/trade"

	"github.com/gin-gonic/gin"
)

type OllamaHandler struct {
	svc          *services.OllamaService
	snapshotSvc  *tradeSvc.SnapshotService
	briefingRepo *repository.BriefingRepository
}

func NewOllamaHandler(svc *services.OllamaService, snapshotSvc *tradeSvc.SnapshotService, briefingRepo *repository.BriefingRepository) *OllamaHandler {
	return &OllamaHandler{svc: svc, snapshotSvc: snapshotSvc, briefingRepo: briefingRepo}
}

type analyzeRequest struct {
	Snapshot     types.GEXResult `json:"snapshot"`
	ConfigSymbol string          `json:"configSymbol"`
}

const maxOllamaHistorySnapshots = 10

func (h *OllamaHandler) Analyze(c *gin.Context) {
	var req analyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	history := h.loadDayHistory(c.Request.Context(), req.ConfigSymbol, &req.Snapshot)

	log.Printf("[ollama] configSymbol=%q  history=%d snapshot(s):", req.ConfigSymbol, len(history))
	for i, s := range history {
		log.Printf("[ollama]   [%d] updatedAt=%s  spot=%.2f  gex=%.4f  zeroGamma=%.2f",
			i, s.UpdatedAt.Format("15:04:05"), s.Market.SpotPrice, s.Gamma.TotalGEX, s.Gamma.ZeroGamma)
	}

	analysis, err := h.svc.AnalyzeSnapshot(c.Request.Context(), &req.Snapshot, history)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save to DB asynchronously
	go h.saveBriefing(req.ConfigSymbol, &req.Snapshot, analysis)

	c.JSON(http.StatusOK, gin.H{"analysis": analysis})
}

func (h *OllamaHandler) saveBriefing(symbol string, r *types.GEXResult, analysis string) {
	if h.briefingRepo == nil || symbol == "" {
		return
	}
	regime := "LONG_GAMMA"
	if r.Market.SpotPrice < r.Gamma.ZeroGamma {
		regime = "SHORT_GAMMA"
	}
	_, err := h.briefingRepo.Create(context.Background(), repository.CreateBriefingParams{
		Symbol:    symbol,
		SpotPrice: r.Market.SpotPrice,
		TotalGex:  r.Gamma.TotalGEX,
		Regime:    regime,
		Analysis:  analysis,
		Model:     h.svc.Model(),
	})
	if err != nil {
		log.Printf("[ollama] briefing save failed for %s: %v", symbol, err)
	} else {
		log.Printf("[ollama] briefing saved for %s", symbol)
	}
}

// GET /api/analyze/history?symbol=ES&limit=10
func (h *OllamaHandler) History(c *gin.Context) {
	symbol := c.Query("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol required"})
		return
	}
	limit := int32(10)
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 50 {
			limit = int32(n)
		}
	}
	rows, err := h.briefingRepo.ListBySymbol(c.Request.Context(), symbol, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}

// loadDayHistory fetches today's snapshots from DB, parses raw_json, and returns
// them sorted chronologically. The current snapshot is appended if not yet saved.
func (h *OllamaHandler) loadDayHistory(ctx context.Context, configSymbol string, current *types.GEXResult) []*types.GEXResult {
	if h.snapshotSvc == nil || configSymbol == "" {
		return []*types.GEXResult{current}
	}

	dbSnaps, err := h.snapshotSvc.ListSnapshotsByDate(ctx, configSymbol, time.Now())
	if err != nil {
		return []*types.GEXResult{current}
	}

	var history []*types.GEXResult
	currentSeen := false
	for _, s := range dbSnaps {
		if len(s.RawJson) == 0 {
			continue
		}
		var r types.GEXResult
		if err := json.Unmarshal(s.RawJson, &r); err != nil {
			continue
		}
		if !current.UpdatedAt.IsZero() && !r.UpdatedAt.IsZero() &&
			r.UpdatedAt.Truncate(time.Second).Equal(current.UpdatedAt.Truncate(time.Second)) {
			currentSeen = true
		}
		history = append(history, &r)
	}

	if !currentSeen {
		history = append(history, current)
	}

	sort.Slice(history, func(i, j int) bool {
		return history[i].UpdatedAt.Before(history[j].UpdatedAt)
	})

	if len(history) > maxOllamaHistorySnapshots {
		history = history[len(history)-maxOllamaHistorySnapshots:]
	}

	return history
}
