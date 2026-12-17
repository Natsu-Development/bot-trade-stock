package market

// Fixed indicator periods: the single source for the chart lines and the screener
// metrics and signals, so the two never drift. They are conventions matching the
// FireAnt / TradingView defaults, not per-config knobs.
const (
	// MA50Period / MA200Period are the SMA periods of the close: the chart's MA50 /
	// MA200 lines and the sma_50 / sma_200 screener metrics.
	MA50Period  = 50
	MA200Period = 200

	// EMAFastPeriod / EMASlowPeriod are EMA 9 and EMA 21 of the close: the ema_9 /
	// ema_21 screener metrics and the "EMA 9 crosses EMA 21" signal.
	EMAFastPeriod = 9
	EMASlowPeriod = 21

	// RSISmoothingPeriod is the EMA period of the RSI smoothing line — the
	// FireAnt / TradingView RSI "Smoothing: EMA, length 14" line, ema(rsi, 14): the
	// chart's RSI-MA line, the rsi_ma_14 metric and the RSI-vs-MA crossing signal.
	RSISmoothingPeriod = 14
)

// IndicatorLines holds the chart's per-bar indicator lines, aligned 1:1 with the
// bars they were computed from. A 0 entry marks a warm-up bar.
type IndicatorLines struct {
	RSI   []float64 // Wilder RSI(rsiPeriod)
	RSIMA []float64 // EMA(RSISmoothingPeriod) of RSI
	MA50  []float64 // SMA(MA50Period) of close
	MA200 []float64 // SMA(MA200Period) of close
}

// Tail returns the lines from index from onward (re-sliced, not copied), e.g. to
// drop the warm-up history in front of the displayed bars.
func (l IndicatorLines) Tail(from int) IndicatorLines {
	return IndicatorLines{
		RSI:   l.RSI[from:],
		RSIMA: l.RSIMA[from:],
		MA50:  l.MA50[from:],
		MA200: l.MA200[from:],
	}
}

// OverlayWarmupBars is how many bars of history the chart fetches BEFORE the first
// displayed bar so every overlay is fully formed there: MA200 needs 199 prior
// closes, and the same history lets Wilder's RSI (and its EMA smoothing) converge
// to the value a long-history platform like FireAnt shows. The extra 10% covers
// bars a calendar span doesn't yield (holiday weeks, trading halts) — FetchSpanForBars
// has no cushion for weekly/monthly cadences.
const OverlayWarmupBars = MA200Period + MA200Period/10
