package handler

import (
	"net/http"
	"strconv"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services/trade"

	"github.com/gin-gonic/gin"
)

type NoteHandler struct {
	svc *trade.NoteService
}

func NewNoteHandler(svc *trade.NoteService) *NoteHandler {
	return &NoteHandler{svc: svc}
}

type addNoteRequest struct {
	Stage string `json:"stage" binding:"required"`
	Body  string `json:"body"  binding:"required"`
}

func (h *NoteHandler) AddNote(c *gin.Context) {
	tradeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	var req addNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	note, err := h.svc.CreateNotes(c.Request.Context(), repository.CreateNoteParams{
		TradeID: tradeID,
		Stage:   req.Stage,
		Body:    req.Body,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, note)
}

// FIX BUG 10: GET /backtest/trades/:id/notes was never registered.
// Tradedetail.jsx calls fetch(`/api/backtest/trades/${id}/notes`) on load —
// without this it always 404'd and notes never appeared on the detail page.
func (h *NoteHandler) ListNotes(c *gin.Context) {
	tradeID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	notes, err := h.svc.ListNotesByTrade(c.Request.Context(), tradeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, notes)
}
