package handler

import (
	"context"
	"net/http"
	"strconv"

	"zakaria-tajer/rulex-market-analytics/internal/repository"
	"zakaria-tajer/rulex-market-analytics/internal/services/trade"
	"zakaria-tajer/rulex-market-analytics/utils"

	"github.com/gin-gonic/gin"
)

type ScreenshotHandler struct {
	screenshotSvc *trade.ScreenshotService
}

func NewScreenshotHandler(screenshotSvc *trade.ScreenshotService) *ScreenshotHandler {
	return &ScreenshotHandler{screenshotSvc: screenshotSvc}
}

func (s *ScreenshotHandler) ListScreenshots(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	screenshots, err := s.screenshotSvc.ListScreenshotsByTrade(context.Background(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, screenshots)
}

func (s *ScreenshotHandler) UploadScreenshot(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid trade id"})
		return
	}

	label := c.PostForm("label")
	if label == "" {
		label = "screenshot"
	}

	storagePath, err := utils.SaveScreenshot(c, "screenshot")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	screenshot, err := s.screenshotSvc.CreateScreenshot(context.Background(), repository.CreateScreenshotParams{
		Label:       label,
		TradeID:     id,
		StoragePath: storagePath,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, screenshot)
}
