// Package valueobject contains value objects for technical analysis.
package valueobject

import (
	marketvo "backend/domain/shared/valueobject/market"
)

// DivergenceType represents the type of divergence.
type DivergenceType string

const (
	BullishDivergence DivergenceType = "bullish"
	BearishDivergence DivergenceType = "bearish"
)

// DivergencePivotPeriod is the fixed pivot period (bars on each side) for RSI
// pivots in divergence detection. It does not follow the user's pivot_period,
// which drives only the price trendlines.
//
// FindBullishDivergences / FindBearishDivergences append DivergencePivotPeriod-1
// empty bars (RSI 0) to a COPY of the bars before finding the RSI pivots. The pivot finder ignores RSI-0
// neighbours, so an RSI low/high in the last bars counts as soon as every real
// bar after it is higher/lower — no waiting for a full right side. The current
// (last) bar is never a pivot. Such a tail pivot can still disappear on a later
// bar (repaint).
const DivergencePivotPeriod = 5

// Divergence is a value object representing a detected divergence pattern.
// It contains two pivots showing the divergence between price and RSI.
type Divergence struct {
	Type        DivergenceType
	FirstPivot  marketvo.MarketData // Older pivot (FROM)
	SecondPivot marketvo.MarketData // Newer pivot (TO)
}
