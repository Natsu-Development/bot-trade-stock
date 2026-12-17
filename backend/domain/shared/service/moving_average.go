package service

import (
	marketvo "backend/domain/shared/valueobject/market"
)

// Moving-average series and their crossovers. Every series function here returns
// a slice aligned 1:1 with its input, using 0 for warm-up bars (not enough history
// yet) — the same convention CalculateRSI uses, so callers and the chart can treat
// 0 as "no value". Build an input series from bars with marketvo.BarField.ValuesFrom.

// SMASeries returns the simple moving average of values at every index:
// out[i] = mean(values[i-period+1 .. i]). Indices before period-1 are 0.
func SMASeries(values []float64, period int) []float64 {
	out := make([]float64, len(values))
	if period <= 0 || len(values) < period {
		return out
	}

	var sum float64
	for i, v := range values {
		sum += v
		if i >= period {
			sum -= values[i-period]
		}
		if i >= period-1 {
			out[i] = sum / float64(period)
		}
	}
	return out
}

// EMASeries returns the exponential moving average of values at every index,
// seeded with the SMA of the first period values: out[period-1] =
// SMA(values[0:period]), then out[i] = values[i]*k + out[i-1]*(1-k) with
// k = 2/(period+1). Indices before period-1 are 0.
func EMASeries(values []float64, period int) []float64 {
	out := make([]float64, len(values))
	if period <= 0 || len(values) < period {
		return out
	}

	var sum float64
	for i := 0; i < period; i++ {
		sum += values[i]
	}
	ema := sum / float64(period)
	out[period-1] = ema

	k := 2.0 / float64(period+1)
	for i := period; i < len(values); i++ {
		ema = values[i]*k + ema*(1-k)
		out[i] = ema
	}
	return out
}

// RSISmoothingSeries returns the RSI smoothing line: the EMA(RSISmoothingPeriod)
// of the RSI carried by data, starting at the first real RSI bar. data must be
// CalculateRSI output for rsiPeriod, whose first rsiPeriod bars are warm-up (RSI
// 0) and are excluded so they never drag the average toward 0. This is the
// FireAnt / TradingView RSI "Smoothing: EMA" line. Bars before
// RSISmoothingStart(rsiPeriod) are 0.
func RSISmoothingSeries(data []marketvo.MarketData, rsiPeriod int) []float64 {
	out := make([]float64, len(data))
	if rsiPeriod < 0 || rsiPeriod >= len(data) {
		return out
	}
	rsiBars := data[rsiPeriod:] // the bars with a real RSI (warm-up skipped)
	rsiValues := marketvo.FieldRSI.ValuesFrom(rsiBars)
	smoothing := EMASeries(rsiValues, marketvo.RSISmoothingPeriod)
	copy(out[rsiPeriod:], smoothing)
	return out
}

// RSISmoothingStart is the first bar index at which the RSI smoothing line is
// formed: rsiPeriod warm-up bars, then RSISmoothingPeriod RSI values. Readiness
// is decided by index, not by a 0 value (a real RSI can be 0).
func RSISmoothingStart(rsiPeriod int) int {
	return rsiPeriod + marketvo.RSISmoothingPeriod - 1
}

// CrossedAbove reports whether line a crossed above line b on the latest bar:
// a was at or below b on the previous bar and is strictly above it now
// (TradingView ta.crossover semantics).
func CrossedAbove(prevA, prevB, curA, curB float64) bool {
	return prevA <= prevB && curA > curB
}

// CrossedBelow reports whether line a crossed below line b on the latest bar:
// a was at or above b on the previous bar and is strictly below it now
// (TradingView ta.crossunder semantics).
func CrossedBelow(prevA, prevB, curA, curB float64) bool {
	return prevA >= prevB && curA < curB
}
