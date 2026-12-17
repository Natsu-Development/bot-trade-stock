package handler

import (
	"net/http"
	"time"

	"backend/application/port/inbound"
	"backend/presentation/http/helper"
	"backend/presentation/http/response"

	"github.com/gin-gonic/gin"
)

// HistoryHandler serves the chart's scroll-back: GET /history/:symbol.
type HistoryHandler struct {
	history    inbound.ChartHistoryLoader
	windowBars int
}

// NewHistoryHandler creates the scroll-back handler. Each chunk spans windowBars
// bars (ANALYSIS_WINDOW_BARS), the same window size as /analyze.
func NewHistoryHandler(history inbound.ChartHistoryLoader, windowBars int) *HistoryHandler {
	return &HistoryHandler{
		history:    history,
		windowBars: windowBars,
	}
}

// History handles GET /history/:symbol — the chunk of bars strictly before
// `before`, with the same per-bar indicator lines (rsi, rsi_ma, ma_50, ma_200)
// as the analyze response's price_history, so the chart can prepend it.
//
// Query parameters:
//   - before (required): YYYY-MM-DD; only bars dated before it are returned
//   - config_id (required): configuration ID (supplies the RSI period)
//   - interval (optional): data interval (defaults to 1D)
//
// An empty price_history means no older data exists.
func (h *HistoryHandler) History(c *gin.Context) {
	beforeParam := c.Query("before")
	before, err := time.Parse("2006-01-02", beforeParam)
	if err != nil {
		response.BadRequest(c, "before is required and must be YYYY-MM-DD")
		return
	}
	// The chunk ends the day before `before`, so a `before` up to tomorrow is valid.
	tomorrow := time.Now().AddDate(0, 0, 1)
	if before.After(tomorrow) {
		response.BadRequest(c, "before cannot be in the future")
		return
	}

	endDate := before.AddDate(0, 0, -1).Format("2006-01-02")
	configID, query, ok := helper.ChartQuery(c, endDate, h.windowBars)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	result, err := h.history.LoadHistory(ctx, query, configID)
	if err != nil {
		helper.RespondChartErr(c, err)
		return
	}
	response.Success(c, http.StatusOK, result)
}
