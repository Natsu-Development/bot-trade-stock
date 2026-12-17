// Package service provides domain services for technical analysis.
package service

import (
	"backend/domain/analysis/valueobject"
	marketvo "backend/domain/shared/valueobject/market"
)

// isValidSupportTrendline checks if two pivots form a valid support line.
// Requires rising lows: prev.Low < curr.Low
func isValidSupportTrendline(prev, curr marketvo.MarketData) bool {
	return prev.Low < curr.Low
}

// isValidResistanceTrendline checks if two pivots form a valid resistance line.
// Requires falling highs: prev.High > curr.High
func isValidResistanceTrendline(prev, curr marketvo.MarketData) bool {
	return prev.High > curr.High
}

// BuildPriceTrendlines builds data's support and resistance trendlines and keeps the
// maxLines most recent lines IN TOTAL across both types (not per type). A line's
// recency is its second (later) pivot, then its first pivot; with the very same
// pivots the support line is kept. Both returned lists are oldest first. Every
// trendline consumer — the chart, the screener flags, the alert jobs and the
// watchlist levels — goes through here, so they all see the same set of lines.
// Pure function.
func BuildPriceTrendlines(data []marketvo.MarketData, pivotPeriod, maxLines int) (support, resistance []valueobject.Trendline) {
	// 1. Support: connect consecutive pivot lows that rise. Oldest line first.
	lows := FindLowPivots(data, marketvo.FieldLow, pivotPeriod)
	support = buildLines(lows, isValidSupportTrendline, valueobject.UptrendSupport)

	// 2. Resistance: connect consecutive pivot highs that fall. Oldest line first.
	highs := FindHighPivots(data, marketvo.FieldHigh, pivotPeriod)
	resistance = buildLines(highs, isValidResistanceTrendline, valueobject.DowntrendResistance)

	// 3. Keep the maxLines newest lines in total: while there are too many, drop the
	// older of the two oldest lines (each list's first one). On a tie, drop resistance.
	for len(support)+len(resistance) > max(maxLines, 0) {
		if len(resistance) == 0 || (len(support) > 0 && isNewer(resistance[0], support[0])) {
			support = support[1:]
		} else {
			resistance = resistance[1:]
		}
	}
	return support, resistance
}

// buildLines connects each pair of consecutive pivots that passes valid.
func buildLines(
	pivots []marketvo.MarketData,
	valid func(prev, curr marketvo.MarketData) bool,
	lineType valueobject.LineType,
) []valueobject.Trendline {
	var lines []valueobject.Trendline
	for i := 1; i < len(pivots); i++ {
		prev, curr := pivots[i-1], pivots[i]
		if valid(prev, curr) {
			lines = append(lines, valueobject.NewTrendline(prev, curr, lineType))
		}
	}
	return lines
}

// isNewer reports whether line a is more recent than line b: later second pivot,
// then later first pivot.
func isNewer(a, b valueobject.Trendline) bool {
	if a.EndPivot.Index != b.EndPivot.Index {
		return a.EndPivot.Index > b.EndPivot.Index
	}
	return a.StartPivot.Index > b.StartPivot.Index
}
