// Package service provides domain services for stock metrics filtering.
package service

import (
	"math"

	analysisvo "backend/domain/analysis/valueobject"
	metricsagg "backend/domain/metrics/aggregate"
	filtervo "backend/domain/shared/valueobject/filter"
)

// Matches reports whether a stock satisfies the filter. Exchanges are a hard
// outer AND (never negated); the rest is a flat two-level scope.
//
// signalsBySymbol maps symbol → that config's daily and weekly signal flags and
// may be nil. The shared StockMetrics is base-only (no signal flags), so the
// per-config signals are the SOLE signal source: a symbol absent from the map —
// or a nil map — evaluates every signal flag as false, and a symbol without
// weekly data (zero WeeklySignalFlags) evaluates every _1w flag as false. Numeric
// and moving-average fields (RS, volume, EMAs, RSI) always read off the shared
// stock, under the field's exact key (BarMetrics, or WeeklyBarMetrics for a _1w key).
func Matches(stock *metricsagg.StockMetrics, f *filtervo.StockFilter, signalsBySymbol map[string]analysisvo.ScreenerSignals) bool {
	// Check exchange filter first (always AND with other conditions, never negated).
	if len(f.Exchanges) > 0 && !matchesExchanges(stock, f.Exchanges) {
		return false
	}

	// Per-config signals are the sole signal source: an absent symbol (or nil map)
	// indexes to the zero Signals — every flag false.
	sig := signalsBySymbol[string(stock.Symbol)]
	res := evalScope(stock, sig, f.Match, f.Conditions, f.Groups)
	if f.Negate {
		return !res
	}
	return res
}

// evalScope combines a level's conditions + groups under one combinator
// (short-circuits). Shared by the top level and each group (groups pass nil groups).
func evalScope(stock *metricsagg.StockMetrics, sig analysisvo.ScreenerSignals, m filtervo.MatchMode, conds []filtervo.Condition, groups []filtervo.Group) bool {
	if len(conds) == 0 && len(groups) == 0 {
		return true // empty scope = match-all; caller applies Negate
	}

	if m == filtervo.MatchOr { // OR
		for _, c := range conds {
			if evalCondition(stock, sig, c) {
				return true
			}
		}
		for _, g := range groups {
			if evalGroup(stock, sig, g) {
				return true
			}
		}
		return false
	}

	for _, c := range conds { // AND (default)
		if !evalCondition(stock, sig, c) {
			return false
		}
	}
	for _, g := range groups {
		if !evalGroup(stock, sig, g) {
			return false
		}
	}
	return true
}

// evalGroup evaluates one group (conditions only, no sub-groups), applying Negate.
func evalGroup(stock *metricsagg.StockMetrics, sig analysisvo.ScreenerSignals, g filtervo.Group) bool {
	res := evalScope(stock, sig, g.Match, g.Conditions, nil)
	if g.Negate {
		return !res
	}
	return res
}

// evalCondition evaluates a single leaf condition against a stock.
//   - field comparison (RhsField set): compare two price/MA fields directly;
//   - signal field: direct boolean comparison (read from the resolved sig);
//   - moving-average field: compare current price vs the MA value;
//   - numeric field: compare the field value vs the condition value.
//
// The field-comparison case is checked FIRST (mirroring Condition.validate's
// branch order) so a price/MA LHS routes here instead of the legacy MA branch.
func evalCondition(stock *metricsagg.StockMetrics, sig analysisvo.ScreenerSignals, c filtervo.Condition) bool {
	switch {
	case c.RhsField != nil:
		// Field-vs-field comparison (e.g. EMA 9 >= EMA 21, Price < SMA 50). Reuse
		// getFieldValue (already resolves current_price + all MAs) and compareNum.
		lhs := getFieldValue(stock, c.Field)
		rhs := getFieldValue(stock, *c.RhsField)
		// Warm-up/no-data guard: indicators return 0 below their period and a
		// no-trade stock has price 0. A 0 operand would spuriously match (e.g.
		// SMA200==0 < EMA9), so exclude when either side is non-positive. Real
		// prices/MAs are always > 0, so no legitimate match is dropped. A missing
		// value (NaN) on either side fails compareNum, so it is no match too.
		if lhs <= 0 || rhs <= 0 {
			return false
		}
		return compareNum(lhs, c.Op, rhs)
	case c.Field.IsSignal():
		return getSignalFieldValue(sig, c.Field) == c.BoolValue()
	default:
		// Numeric comparison (RS, volume, price-change, RSI, and current_price-vs-number).
		// A bare moving-average leaf can never reach here — validate() rejects an MA
		// field without an RhsField, so every price/MA comparison is the field-vs-field
		// case above.
		// A nullable field with no value (e.g. RSI not formed yet on a new listing) is
		// NaN: compareNum is false for every operator, so it never matches "RSI 14 < 30".
		v := getFieldValue(stock, c.Field)
		return compareNum(v, c.Op, c.Val())
	}
}

// compareNum applies a comparison operator between two numbers. A NaN operand (a
// missing value) makes every comparison false.
func compareNum(fieldValue float64, op filtervo.FilterOperator, value float64) bool {
	switch op {
	case filtervo.OperatorGreaterThanOrEqual:
		return fieldValue >= value
	case filtervo.OperatorLessThanOrEqual:
		return fieldValue <= value
	case filtervo.OperatorGreaterThan:
		return fieldValue > value
	case filtervo.OperatorLessThan:
		return fieldValue < value
	default:
		// '=' never reaches here — Condition.validate rejects numeric and
		// field-vs-field equality, and signals use a direct boolean compare.
		return false
	}
}

// getFieldValue returns the stored value under the field's key, or NaN when there is
// none (a nullable RSI value not formed yet, or a key this function does not read).
// NaN makes every comparison false, so the condition never matches (never a silent 0).
func getFieldValue(stock *metricsagg.StockMetrics, field filtervo.FilterField) float64 {
	d, w := stock.BarMetrics, stock.WeeklyBarMetrics
	switch field {
	case filtervo.FieldRS1M:
		return float64(stock.RS1M)
	case filtervo.FieldRS3M:
		return float64(stock.RS3M)
	case filtervo.FieldRS6M:
		return float64(stock.RS6M)
	case filtervo.FieldRS9M:
		return float64(stock.RS9M)
	case filtervo.FieldRS52W:
		return float64(stock.RS52W)
	case filtervo.FieldCurrentPrice:
		return stock.CurrentPrice
	case filtervo.FieldPriceChangePct:
		return d.PriceChangePct
	case filtervo.FieldCurrentVolume:
		return float64(d.CurrentVolume)
	case filtervo.FieldVolumeSMA20:
		return float64(d.VolumeSMA20)
	case filtervo.FieldVolumeVsSMA:
		return d.VolumeVsSMA
	case filtervo.FieldEMA9:
		return d.EMA9
	case filtervo.FieldEMA21:
		return d.EMA21
	case filtervo.FieldSMA50:
		return d.SMA50
	case filtervo.FieldSMA200:
		return d.SMA200
	case filtervo.FieldRSI14:
		return optionalValue(d.RSI14)
	case filtervo.FieldRSIMA14:
		return optionalValue(d.RSIMA14)
	case filtervo.FieldWeeklyEMA9:
		return w.EMA9
	case filtervo.FieldWeeklyEMA21:
		return w.EMA21
	case filtervo.FieldWeeklySMA50:
		return w.SMA50
	case filtervo.FieldWeeklySMA200:
		return w.SMA200
	case filtervo.FieldWeeklyRSI14:
		return optionalValue(w.RSI14)
	case filtervo.FieldWeeklyRSIMA14:
		return optionalValue(w.RSIMA14)
	default:
		return math.NaN()
	}
}

// optionalValue unwraps a nullable metric: *p, or NaN when nil.
func optionalValue(p *float64) float64 {
	if p == nil {
		return math.NaN()
	}
	return *p
}

// matchesExchanges checks if the stock's exchange is in the allowed list.
func matchesExchanges(stock *metricsagg.StockMetrics, exchanges []string) bool {
	for _, exchange := range exchanges {
		if string(stock.Exchange) == exchange {
			return true
		}
	}
	return false
}

// getSignalFieldValue returns the config's flag stored under the field's key (false
// for a symbol with no flags, or a key this function does not read).
func getSignalFieldValue(sigs analysisvo.ScreenerSignals, field filtervo.FilterField) bool {
	d, w := sigs.SignalFlags, sigs.WeeklySignalFlags
	switch field {
	case filtervo.FieldHasBreakoutPotential:
		return d.HasBreakoutPotential
	case filtervo.FieldHasBreakoutConfirmed:
		return d.HasBreakoutConfirmed
	case filtervo.FieldHasBreakdownPotential:
		return d.HasBreakdownPotential
	case filtervo.FieldHasBreakdownConfirmed:
		return d.HasBreakdownConfirmed
	case filtervo.FieldHasBullishRSI:
		return d.HasBullishRSI
	case filtervo.FieldHasBearishRSI:
		return d.HasBearishRSI
	case filtervo.FieldRSICrossAboveMA:
		return d.RSICrossAboveMA
	case filtervo.FieldRSICrossBelowMA:
		return d.RSICrossBelowMA
	case filtervo.FieldEMACrossAbove:
		return d.EMACrossAbove
	case filtervo.FieldEMACrossBelow:
		return d.EMACrossBelow
	case filtervo.FieldHasBreakoutPotential1W:
		return w.HasBreakoutPotential
	case filtervo.FieldHasBreakoutConfirmed1W:
		return w.HasBreakoutConfirmed
	case filtervo.FieldHasBreakdownPotential1W:
		return w.HasBreakdownPotential
	case filtervo.FieldHasBreakdownConfirmed1W:
		return w.HasBreakdownConfirmed
	case filtervo.FieldHasBullishRSI1W:
		return w.HasBullishRSI
	case filtervo.FieldHasBearishRSI1W:
		return w.HasBearishRSI
	case filtervo.FieldRSICrossAboveMA1W:
		return w.RSICrossAboveMA
	case filtervo.FieldRSICrossBelowMA1W:
		return w.RSICrossBelowMA
	case filtervo.FieldEMACrossAbove1W:
		return w.EMACrossAbove
	case filtervo.FieldEMACrossBelow1W:
		return w.EMACrossBelow
	default:
		return false
	}
}
