package handler

import (
	"net/http"
	"strconv"

	"zakaria-tajer/rulex-market-analytics/internal/db"
	"zakaria-tajer/rulex-market-analytics/internal/services"

	"github.com/gin-gonic/gin"
)

type InstrumentConfigHandler struct {
	svc *services.InstrumentConfigService
}

func NewInstrumentConfigHandler(svc *services.InstrumentConfigService) *InstrumentConfigHandler {
	return &InstrumentConfigHandler{svc: svc}
}

type instrumentConfigResponse struct {
	ID              int64  `json:"id"`
	Label           string `json:"label"`
	Symbol          string `json:"symbol"`
	ConfigSymbol    string `json:"configSymbol"`
	Contract        string `json:"contract"`
	Eom             string `json:"eom"`
	MonthlyContract string `json:"monthly_contract"`
}

func toResponse(c db.InstrumentConfig) instrumentConfigResponse {
	return instrumentConfigResponse{
		ID:              c.ID,
		Label:           c.Label,
		Symbol:          c.Symbol,
		ConfigSymbol:    c.ConfigSymbol,
		Contract:        c.Contract,
		Eom:             c.Eom,
		MonthlyContract: c.MonthlyContract,
	}
}

func (h *InstrumentConfigHandler) List(c *gin.Context) {
	items, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	out := make([]instrumentConfigResponse, len(items))
	for i, item := range items {
		out[i] = toResponse(item)
	}
	c.JSON(http.StatusOK, out)
}

type createInstrumentConfigBody struct {
	Label           string `json:"label" binding:"required"`
	Symbol          string `json:"symbol" binding:"required"`
	ConfigSymbol    string `json:"configSymbol" binding:"required"`
	Contract        string `json:"contract"`
	Eom             string `json:"eom"`
	MonthlyContract string `json:"monthly_contract"`
}

func (h *InstrumentConfigHandler) Create(c *gin.Context) {
	var body createInstrumentConfigBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.svc.Create(c.Request.Context(), db.CreateInstrumentConfigParams{
		Label:           body.Label,
		Symbol:          body.Symbol,
		ConfigSymbol:    body.ConfigSymbol,
		Contract:        body.Contract,
		Eom:             body.Eom,
		MonthlyContract: body.MonthlyContract,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, toResponse(item))
}

type updateInstrumentConfigBody struct {
	Label           string `json:"label" binding:"required"`
	Symbol          string `json:"symbol" binding:"required"`
	ConfigSymbol    string `json:"configSymbol" binding:"required"`
	Contract        string `json:"contract"`
	Eom             string `json:"eom"`
	MonthlyContract string `json:"monthly_contract"`
}

func (h *InstrumentConfigHandler) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var body updateInstrumentConfigBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := h.svc.Update(c.Request.Context(), db.UpdateInstrumentConfigParams{
		ID:              id,
		Label:           body.Label,
		Symbol:          body.Symbol,
		ConfigSymbol:    body.ConfigSymbol,
		Contract:        body.Contract,
		Eom:             body.Eom,
		MonthlyContract: body.MonthlyContract,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, toResponse(item))
}

func (h *InstrumentConfigHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
