package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"

	"zakaria-tajer/rulex-market-analytics/internal/options/types"
	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services"
	tradeSvc "zakaria-tajer/rulex-market-analytics/internal/services/trade"
	"zakaria-tajer/rulex-market-analytics/middleware"
	"zakaria-tajer/rulex-market-analytics/utils"

	"github.com/gin-gonic/gin"
)

type BarChartHandler struct {
	BarchartPrv      *services.BarchartProviderService
	OptionsService   *services.OptionsService
	ContractsService *services.ContractsService
	Finnhub          *services.FinnhubService
	snapshotSvc      *tradeSvc.SnapshotService
	mu               sync.RWMutex
	token            string
	cookie           string
	isRefreshing     bool
	refreshMu        sync.Mutex
	auth             *middleware.AuthMiddleware
	pricePath        string
}

func NewProviderHandler(svc *services.BarchartProviderService, auth *middleware.AuthMiddleware, pricePath string, contractsService *services.ContractsService, optionsService *services.OptionsService, snapshotSvc *tradeSvc.SnapshotService) *BarChartHandler {
	return &BarChartHandler{
		BarchartPrv:      svc,
		auth:             auth,
		pricePath:        pricePath,
		ContractsService: contractsService,
		OptionsService:   optionsService,
		snapshotSvc:      snapshotSvc,
	}
}

func (ch *BarChartHandler) getCredentials() (string, string) {
	ch.mu.RLock()
	defer ch.mu.RUnlock()
	return ch.token, ch.cookie
}
func (ch *BarChartHandler) refreshCredentials() error {
	// prevent multiple simultaneous refreshes
	ch.refreshMu.Lock()
	if ch.isRefreshing {
		ch.refreshMu.Unlock()
		// wait for existing refresh to finish instead of starting a new one
		ch.mu.RLock()
		defer ch.mu.RUnlock()
		return nil
	}
	ch.isRefreshing = true
	ch.refreshMu.Unlock()

	defer func() {
		ch.refreshMu.Lock()
		ch.isRefreshing = false
		ch.refreshMu.Unlock()
	}()

	if err := utils.GetCookie(); err != nil {
		return err
	}

	ch.mu.Lock()
	defer ch.mu.Unlock()
	ch.token = os.Getenv("TOKEN")
	ch.cookie = os.Getenv("COOKIE")
	return nil
}

func (ch *BarChartHandler) ComputeLevels(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := ch.BarchartPrv.ComputeGEX(token, cookie, req, ch.auth.GetCredentials, ch.auth.Refresh)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	go ch.saveSnapshot(req, data)

	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) saveSnapshot(req types.ComputeRequest, data *types.GEXResult) {
	prev, err := ch.snapshotSvc.GetLatestSnapshotBySymbol(context.Background(), req.ConfigSymbol)
	if err == nil {
		var prevData types.GEXResult
		if jsonErr := json.Unmarshal(prev.RawJson, &prevData); jsonErr == nil {
			changes := snapshotDiff(&prevData, data)
			if len(changes) == 0 {
				return
			}
			log.Printf("snapshot: saving %s — changed: %s", req.ConfigSymbol, strings.Join(changes, ", "))
		}
	}

	raw, err := json.Marshal(data)
	if err != nil {
		log.Printf("snapshot: marshal failed: %v", err)
		return
	}

	var ddUpper, ddLower float64
	if len(data.Risk.DDBands) > 0 {
		ddUpper = data.Risk.DDBands[0].Upper
		ddLower = data.Risk.DDBands[0].Lower
	}

	params := repository.CreateSnapshotParams{
		Instrument:   req.Symbol,
		Symbol:       req.ConfigSymbol,
		SpotPrice:    utils.FloatToNumeric(data.Market.SpotPrice),
		TotalGex:     utils.FloatToNumeric(data.Gamma.TotalGEX),
		TotalDex:     utils.FloatToNumeric(data.Delta.TotalDEX),
		ZeroGamma:    utils.FloatToNumeric(data.Gamma.ZeroGamma),
		Regime:       utils.StringToText(data.Gamma.ZeroGammaCtx.Regime),
		DdUpper:      utils.FloatToNumeric(ddUpper),
		DdLower:      utils.FloatToNumeric(ddLower),
		PutCallRatio: utils.FloatToNumeric(data.Positioning.PutCallRatio),
		RiskState:    utils.StringToText(data.Risk.DDContext.RiskState),
		RawJson:      raw,
	}

	if _, err := ch.snapshotSvc.CreateSnapshot(context.Background(), params); err != nil {
		log.Printf("snapshot: save failed for %s: %v", req.ConfigSymbol, err)
	}
}

func snapshotDiff(prev, curr *types.GEXResult) []string {
	r2 := func(v float64) float64 { return math.Round(v*100) / 100 }

	var changes []string
	check := func(name string, a, b float64) {
		if r2(a) != r2(b) {
			changes = append(changes, fmt.Sprintf("%s %.2f→%.2f", name, a, b))
		}
	}

	check("spot", prev.Market.SpotPrice, curr.Market.SpotPrice)
	check("gex", prev.Gamma.TotalGEX, curr.Gamma.TotalGEX)
	check("dex", prev.Delta.TotalDEX, curr.Delta.TotalDEX)
	check("zero_gamma", prev.Gamma.ZeroGamma, curr.Gamma.ZeroGamma)
	check("mhp", float64(prev.Gamma.MHP.Strike), float64(curr.Gamma.MHP.Strike))
	check("charm", prev.Gamma.CharmExposure, curr.Gamma.CharmExposure)
	check("vanna", prev.Gamma.VannaExposure, curr.Gamma.VannaExposure)

	var prevUpper, prevLower, currUpper, currLower float64
	if len(prev.Risk.DDBands) > 0 {
		prevUpper = prev.Risk.DDBands[0].Upper
		prevLower = prev.Risk.DDBands[0].Lower
	}
	if len(curr.Risk.DDBands) > 0 {
		currUpper = curr.Risk.DDBands[0].Upper
		currLower = curr.Risk.DDBands[0].Lower
	}
	check("dd_upper", prevUpper, currUpper)
	check("dd_lower", prevLower, currLower)

	check("oi_cluster", float64(prev.Positioning.MaxCluster.Strike), float64(curr.Positioning.MaxCluster.Strike))
	if prev.Positioning.MaxCluster.TotalOI != curr.Positioning.MaxCluster.TotalOI {
		changes = append(changes, fmt.Sprintf("oi %d→%d", prev.Positioning.MaxCluster.TotalOI, curr.Positioning.MaxCluster.TotalOI))
	}
	if prev.Positioning.TotalVolume != curr.Positioning.TotalVolume {
		changes = append(changes, fmt.Sprintf("volume %d→%d", prev.Positioning.TotalVolume, curr.Positioning.TotalVolume))
	}

	return changes
}

func (ch *BarChartHandler) ComputeMonthlyLevels(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := ch.BarchartPrv.ComputeMonthlyGEX(token, cookie, req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) FetchData(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, _, _, _, err := ch.BarchartPrv.FetchAllData(token, cookie, req)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) FetchOptionsData(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := ch.OptionsService.FetchOptionsPrice(token, cookie, ch.BarchartPrv.Config, req)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) FetchOptionGreeks(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := ch.OptionsService.FetchOptionsGreeks(token, cookie, ch.BarchartPrv.Config, req)

	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) FetchContractsData(c *gin.Context) {
	token, cookie := ch.auth.GetCredentials()

	var req types.ComputeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := ch.ContractsService.FetchContractsData(token, cookie, req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, data)
}

func (ch *BarChartHandler) FetchStocksSymbols(c *gin.Context) {

	var req types.DDRatioRequestBody
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	stocks_data := ch.Finnhub.DDRatios(req.Token)

	c.JSON(http.StatusOK, stocks_data)
}
