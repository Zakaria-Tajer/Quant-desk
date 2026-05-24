package handler

import (
	"net/http"

	"zakaria-tajer/rulex-market-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

type FinnhubHandler struct {
	svc *services.FinnhubService
}

func NewFinnhubHandler(svc *services.FinnhubService) *FinnhubHandler {
	return &FinnhubHandler{svc: svc}
}

func (h *FinnhubHandler) GetDDRatio(c *gin.Context) {
	if h.svc == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "finnhub service unavailable"})
		return
	}

	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	reset := c.Query("reset") == "1" || c.Query("reset") == "true"

	if reset {
		dd := h.svc.ResetDDRatios("")
		if dd.Error != "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": dd.Error})
			return
		}
		c.JSON(http.StatusOK, dd)
		return
	}

	resultDTO := h.svc.DDRatios("")
	if resultDTO.Error != "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": resultDTO.Error})
		return
	}
	c.JSON(http.StatusOK, resultDTO)
}
