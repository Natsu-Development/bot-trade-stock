// Package market provides market-related value objects shared across all bounded contexts.
package market

import "time"

// MarketData represents complete OHLCV data with Index and optional RSI.
// Index is 0-based position in the data array.
// RSI is 0 if not calculated yet.
// This is a value object - immutable data record shared across all bounded contexts.
type MarketData struct {
	Index  int
	Date   string
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume int64
	RSI    float64
}

// WithRSI returns a copy of MarketData with RSI set.
func (m MarketData) WithRSI(rsi float64) MarketData {
	m.RSI = rsi
	return m
}

// IsValid returns true if OHLC data is valid.
func (m MarketData) IsValid() bool {
	return m.High >= m.Low &&
		m.Close >= m.Low &&
		m.Close <= m.High &&
		m.Open >= m.Low &&
		m.Open <= m.High &&
		m.High > 0 &&
		m.Low > 0
}

// SplitAtDay splits oldest-first bars at start's calendar day: before holds the
// bars dated before it, window the bars dated on/after it. The window is copied and
// re-indexed from 0, because analysis matches pivots by MarketData.Index; before
// is a sub-slice of bars (not a copy). Cutting at start also drops a bar a provider
// dates before it (e.g. a weekly bar dated on the Monday of a mid-week start), so
// the window is the same whichever provider answered.
func SplitAtDay(bars []MarketData, start time.Time) (before, window []MarketData) {
	day := start.Format(dateLayout)
	cut := len(bars)
	for i, b := range bars {
		if b.Date >= day {
			cut = i
			break
		}
	}

	window = make([]MarketData, len(bars)-cut)
	for i, b := range bars[cut:] {
		b.Index = i
		window[i] = b
	}
	return bars[:cut], window
}
