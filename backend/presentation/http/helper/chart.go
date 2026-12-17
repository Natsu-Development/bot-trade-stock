// Package helper holds request-parsing and response helpers shared by the HTTP handlers.
package helper

import (
	"errors"

	"backend/domain/config"
	marketvo "backend/domain/shared/valueobject/market"
	"backend/presentation/http/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ChartQuery reads the parameters both chart endpoints (/analyze, /history) share,
// config_id (required) and interval (default 1D), and builds the query for the
// window of windowBars bars ending at endDate ("" = today). On bad input it writes
// the 400 and returns ok=false.
func ChartQuery(c *gin.Context, endDate string, windowBars int) (configID string, q marketvo.MarketDataQuery, ok bool) {
	configID = c.Query("config_id")
	if configID == "" {
		response.BadRequest(c, "config_id is required")
		return "", q, false
	}
	intervalStr := c.DefaultQuery("interval", "1D")
	interval, err := marketvo.NewInterval(intervalStr)
	if err != nil {
		msg := err.Error()
		response.BadRequest(c, msg)
		return "", q, false
	}

	symbol := c.Param("symbol")
	span := marketvo.FetchSpanForBars(interval, windowBars)
	q, err = marketvo.NewMarketDataQuery(symbol, endDate, intervalStr, span)
	if err != nil {
		msg := err.Error()
		response.BadRequest(c, msg)
		return "", q, false
	}
	return configID, q, true
}

// RespondChartErr writes a chart endpoint's error: 404 for an unknown config;
// anything else is logged with the request URI (symbol + all query params) and
// answered with a 500.
func RespondChartErr(c *gin.Context, err error) {
	if errors.Is(err, config.ErrConfigNotFound) {
		response.NotFound(c, "configuration")
		return
	}
	zap.L().Error("Chart request failed",
		zap.String("request", c.Request.RequestURI),
		zap.Error(err),
	)
	response.InternalError(c, "Internal server error")
}
