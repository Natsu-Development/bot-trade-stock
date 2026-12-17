package valueobject

// SignalFlags is the per-config result of running trendline, RSI-divergence,
// RSI-vs-smoothing-line and EMA 9 / EMA 21 crossing analysis over a single
// symbol's bars: the ten boolean screener flags, each counted only when its most
// recent point falls inside the config's signal recency window. ComputeSignalFlags
// is interval-agnostic; its result is held under the daily screener keys here, and
// under the weekly keys as WeeklySignalFlags.
//
// It is a pure VALUE, never stored in Mongo (per-config, recomputed from the bars).
// The tick-time resistance/support levels are a SEPARATE concern (AlertTrendline).
type SignalFlags struct {
	HasBreakoutPotential  bool `json:"has_breakout_potential"`
	HasBreakoutConfirmed  bool `json:"has_breakout_confirmed"`
	HasBreakdownPotential bool `json:"has_breakdown_potential"`
	HasBreakdownConfirmed bool `json:"has_breakdown_confirmed"`
	HasBullishRSI         bool `json:"has_bullish_rsi"`
	HasBearishRSI         bool `json:"has_bearish_rsi"`
	RSICrossAboveMA       bool `json:"rsi_cross_above_ma"`
	RSICrossBelowMA       bool `json:"rsi_cross_below_ma"`
	EMACrossAbove         bool `json:"ema_9_cross_above_ema_21"`
	EMACrossBelow         bool `json:"ema_9_cross_below_ema_21"`
}

// WeeklySignalFlags is SignalFlags computed on the weekly bars, under the weekly
// screener keys (each daily key + "_1w"). Its fields must stay identical to
// SignalFlags, so AsWeekly can convert one into the other; the compiler rejects
// AsWeekly the moment the two types differ.
type WeeklySignalFlags struct {
	HasBreakoutPotential  bool `json:"has_breakout_potential_1w"`
	HasBreakoutConfirmed  bool `json:"has_breakout_confirmed_1w"`
	HasBreakdownPotential bool `json:"has_breakdown_potential_1w"`
	HasBreakdownConfirmed bool `json:"has_breakdown_confirmed_1w"`
	HasBullishRSI         bool `json:"has_bullish_rsi_1w"`
	HasBearishRSI         bool `json:"has_bearish_rsi_1w"`
	RSICrossAboveMA       bool `json:"rsi_cross_above_ma_1w"`
	RSICrossBelowMA       bool `json:"rsi_cross_below_ma_1w"`
	EMACrossAbove         bool `json:"ema_9_cross_above_ema_21_1w"`
	EMACrossBelow         bool `json:"ema_9_cross_below_ema_21_1w"`
}

// AsWeekly returns these flags under the weekly (_1w) keys: how a
// ComputeSignalFlags result computed on weekly bars is stored.
func (s SignalFlags) AsWeekly() WeeklySignalFlags { return WeeklySignalFlags(s) }

// ScreenerSignals is one symbol's per-config flags on both intervals. Both halves
// are embedded, so the screener row (dto.ScreenerStock) carries all twenty flags
// flat under their exact keys. A symbol without weekly bars has every _1w flag false.
type ScreenerSignals struct {
	SignalFlags
	WeeklySignalFlags
}

// AlertTrendline is the tick-time resistance / support levels (and the proximity
// they were computed at) the 15s watchlist evaluator fires on. ComputeAlertTrendline
// produces it from the trendline pipeline ALONE (no RSI-divergence work). The
// per-config alert store keeps ONLY these (lean, watched-symbols-only).
type AlertTrendline struct {
	Resistance float64
	Support    float64
	Proximity  float64
}
