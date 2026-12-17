// Package service provides domain services for technical analysis.
package service

import (
	"slices"
	"sort"

	analysisvo "backend/domain/analysis/valueobject"
	marketvo "backend/domain/shared/valueobject/market"
)

// FindBullishDivergences detects bullish divergences (price lower low, RSI higher
// low) between consecutive RSI low pivots of data, which must carry RSI. The
// pivots use the fixed divergence pivot period on a padded copy (see
// padForDivergence); rangeMin/rangeMax bound the bars between the two pivots.
// Pure function; data is not modified.
func FindBullishDivergences(
	data []marketvo.MarketData,
	rangeMin, rangeMax int,
) []analysisvo.Divergence {
	// RSI low pivots with the fixed divergence period, on a padded copy so tail pivots
	// count, newer pivots first for the pairwise scan.
	padded := padForDivergence(data)
	pivots := FindLowPivots(padded, marketvo.FieldRSI, analysisvo.DivergencePivotPeriod)
	pivots = sortDescending(pivots)

	var results []analysisvo.Divergence

	if len(pivots) < 2 {
		return results
	}

	// Check adjacent pivot pairs
	for i := 0; i < len(pivots)-1; i++ {
		current := pivots[i]
		previous := pivots[i+1]

		barsBetween := current.Index - previous.Index
		if barsBetween < rangeMin || barsBetween > rangeMax {
			continue
		}

		// Bullish: Price makes Lower Low, RSI makes Higher Low
		if current.Low < previous.Low && current.RSI > previous.RSI {
			results = append(results, analysisvo.Divergence{
				Type:        analysisvo.BullishDivergence,
				FirstPivot:  previous,
				SecondPivot: current,
			})
		}
	}

	return results
}

// FindBearishDivergences detects bearish divergences (price higher high, RSI lower
// high) between consecutive RSI high pivots of data, which must carry RSI. Same
// pivot rules as FindBullishDivergences. Pure function; data is not modified.
func FindBearishDivergences(
	data []marketvo.MarketData,
	rangeMin, rangeMax int,
) []analysisvo.Divergence {
	// RSI high pivots with the fixed divergence period, on a padded copy so tail pivots
	// count, newer pivots first for the pairwise scan.
	padded := padForDivergence(data)
	pivots := FindHighPivots(padded, marketvo.FieldRSI, analysisvo.DivergencePivotPeriod)
	pivots = sortDescending(pivots)

	var results []analysisvo.Divergence

	if len(pivots) < 2 {
		return results
	}

	// Check adjacent pivot pairs
	for i := 0; i < len(pivots)-1; i++ {
		current := pivots[i]
		previous := pivots[i+1]

		barsBetween := current.Index - previous.Index
		if barsBetween < rangeMin || barsBetween > rangeMax {
			continue
		}

		// Bearish: Price makes Higher High, RSI makes Lower High
		if current.High > previous.High && current.RSI < previous.RSI {
			results = append(results, analysisvo.Divergence{
				Type:        analysisvo.BearishDivergence,
				FirstPivot:  previous,
				SecondPivot: current,
			})
		}
	}

	return results
}

// sortDescending sorts pivots by index in descending order (newer pivots first).
// Required for divergence detection which processes most recent pivots first.
func sortDescending(pivots []marketvo.MarketData) []marketvo.MarketData {
	sort.Slice(pivots, func(i, j int) bool {
		return pivots[i].Index > pivots[j].Index
	})
	return pivots
}

// padForDivergence returns a copy of data with DivergencePivotPeriod-1 empty bars
// (RSI 0) appended. The pivot finder ignores RSI-0 neighbours, so an RSI low/high
// in the last bars counts as soon as every real bar after it is higher/lower (see
// analysisvo.DivergencePivotPeriod).
func padForDivergence(data []marketvo.MarketData) []marketvo.MarketData {
	return slices.Concat(data, make([]marketvo.MarketData, analysisvo.DivergencePivotPeriod-1))
}
