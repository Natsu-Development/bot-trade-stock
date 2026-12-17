// Package aggregate provides stock metrics domain model including RS ratings and volume analysis.
package aggregate

import (
	metricsvo "backend/domain/metrics/valueobject"
	marketvo "backend/domain/shared/valueobject/market"
)

// StockMetrics represents comprehensive metrics for a single stock. It carries
// CONFIG-INDEPENDENT metrics only: identity, the cross-universe RS percentile
// ratings (assigned by Calculator.RankAll), and the bar metrics of the daily and
// the weekly bars, both from Calculator.CalculateBaseMetrics. Every value is stored
// and returned under its exact screener key, flat: the daily keys via BarMetrics,
// the weekly _1w keys via WeeklyBarMetrics (ADR-0009).
//
// The per-config trendline/divergence signal flags and the tick-time
// resistance/support levels are NOT stored here: they live in their own cache
// layers — analysisvo.ScreenerSignals (the screener's per-config signals,
// dto.ScreenerStock) and analysisvo.AlertTrendline (the watchlist alert-level store) —
// each computed per config from the shared snapshot's bars. A document written
// before ADR-0009 holds the weekly values in a nested "weekly" object instead of the
// _1w keys; the driver ignores it, so they read zero/nil until the next refresh.
type StockMetrics struct {
	Symbol   marketvo.Symbol   `json:"symbol" bson:"symbol"`
	Name     string            `json:"name" bson:"name"`         // Vietnamese stock name from listallstock
	Exchange marketvo.Exchange `json:"exchange" bson:"exchange"` // HOSE, HNX, UPCOM

	// Daily only. RS percentiles (1-99, 0 if not enough data) are assigned by
	// Calculator.RankAll from every stock's PeriodReturns.
	RS1M          int                     `json:"rs_1m" bson:"rs_1m"`
	RS3M          int                     `json:"rs_3m" bson:"rs_3m"`
	RS6M          int                     `json:"rs_6m" bson:"rs_6m"`
	RS9M          int                     `json:"rs_9m" bson:"rs_9m"`
	RS52W         int                     `json:"rs_52w" bson:"rs_52w"`
	PeriodReturns metricsvo.PeriodReturns `json:"period_returns" bson:"period_returns"`
	CurrentPrice  float64                 `json:"current_price" bson:"current_price"` // latest daily close

	// Bar metrics of both intervals, both inlined so every key sits at the top level
	// in BSON and JSON: daily under the daily keys (ema_9, rsi_14, …), weekly under
	// the _1w keys (ema_9_1w, rsi_14_1w, …). Read them as m.BarMetrics.EMA9 /
	// m.WeeklyBarMetrics.EMA9 (the shared field names make m.EMA9 ambiguous).
	metricsvo.BarMetrics       `bson:",inline"`
	metricsvo.WeeklyBarMetrics `bson:",inline"`
}
