package handler

import (
	"net/http"

	"backend/application/port/inbound"
	"backend/presentation/http/helper"
	"backend/presentation/http/response"

	"github.com/gin-gonic/gin"
)

// AnalyzeHandler serves GET /analyze/:symbol: the analysis (divergences,
// trendlines, signals) plus the chart bars of the window.
type AnalyzeHandler struct {
	analyzer   inbound.Analyzer
	windowBars int
}

// NewAnalyzeHandler creates the analyze handler. windowBars is the operator-set bar
// count (ANALYSIS_WINDOW_BARS), interval-scaled into the fetch span per request.
func NewAnalyzeHandler(analyzer inbound.Analyzer, windowBars int) *AnalyzeHandler {
	return &AnalyzeHandler{
		analyzer:   analyzer,
		windowBars: windowBars,
	}
}

// Analyze handles GET /analyze/:symbol request.
// Returns a unified response containing bullish divergence, bearish divergence,
// trendline signals and the window's chart bars (price_history) in a single API call.
//
// Query parameters:
//   - config_id (required): Configuration ID for analysis
//   - end_date (optional): End date for analysis (defaults to today)
//   - interval (optional): Data interval (defaults to 1D)
//
// startDate is automatically calculated as (end_date - the interval-scaled
// fetch span for the operator-set window bar count).
func (h *AnalyzeHandler) Analyze(c *gin.Context) {
	endDate := c.Query("end_date")
	configID, query, ok := helper.ChartQuery(c, endDate, h.windowBars)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	result, err := h.analyzer.Execute(ctx, query, configID)
	if err != nil {
		helper.RespondChartErr(c, err)
		return
	}
	response.Success(c, http.StatusOK, result)
}
