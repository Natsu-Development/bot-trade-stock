package inbound

import (
	"context"

	"backend/application/dto"
	marketvo "backend/domain/shared/valueobject/market"
)

// ChartHistoryLoader serves older chart bars for the chart's scroll-back: the bars
// inside the query window, carrying the same per-bar indicator lines as the
// Analyzer's price_history. Returns an empty result when no older data exists.
type ChartHistoryLoader interface {
	LoadHistory(ctx context.Context, q marketvo.MarketDataQuery, configID string) (*dto.PriceHistoryResult, error)
}
