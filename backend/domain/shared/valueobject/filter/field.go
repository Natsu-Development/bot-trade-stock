// Package filter provides shared immutable value objects for screener filter bounded contexts.
// This is part of the Shared Kernel pattern - explicitly shared model elements that
// all contexts agree on and use consistently.
package filter

import (
	"encoding/json"
	"errors"
	"strings"
)

var (
	// ErrInvalidFilterField is returned when filter field validation fails.
	ErrInvalidFilterField = errors.New("filter field must be a valid screener field identifier")
)

// FilterField is a value object representing a screener filter field.
// Immutable - use NewFilterField to create validated instances.
type FilterField string

// Valid screener filter fields.
const (
	FieldRS1M          FilterField = "rs_1m"
	FieldRS3M          FilterField = "rs_3m"
	FieldRS6M          FilterField = "rs_6m"
	FieldRS9M          FilterField = "rs_9m"
	FieldRS52W         FilterField = "rs_52w"
	FieldVolumeVsSMA   FilterField = "volume_vs_sma"
	FieldCurrentVolume FilterField = "current_volume"
	FieldVolumeSMA20   FilterField = "volume_sma20"

	// Price fields
	FieldCurrentPrice   FilterField = "current_price"
	FieldPriceChangePct FilterField = "price_change_pct"

	// Moving average fields
	FieldEMA9   FilterField = "ema_9"
	FieldEMA21  FilterField = "ema_21"
	FieldSMA50  FilterField = "sma_50"
	FieldSMA200 FilterField = "sma_200"

	// RSI fields: Wilder RSI(14) and its EMA(14) smoothing line
	FieldRSI14   FilterField = "rsi_14"
	FieldRSIMA14 FilterField = "rsi_ma_14"

	// Signal fields (boolean)
	FieldHasBreakoutPotential  FilterField = "has_breakout_potential"
	FieldHasBreakoutConfirmed  FilterField = "has_breakout_confirmed"
	FieldHasBreakdownPotential FilterField = "has_breakdown_potential"
	FieldHasBreakdownConfirmed FilterField = "has_breakdown_confirmed"
	FieldHasBullishRSI         FilterField = "has_bullish_rsi"
	FieldHasBearishRSI         FilterField = "has_bearish_rsi"

	// RSI-vs-smoothing-line crossings (boolean): the most recent crossing went
	// up / down within the config's signal recency window. Per-config, like the
	// signals above (from SignalFlags).
	FieldRSICrossAboveMA FilterField = "rsi_cross_above_ma"
	FieldRSICrossBelowMA FilterField = "rsi_cross_below_ma"

	// EMA 9 vs EMA 21 crossings (boolean): the most recent crossing went up / down
	// within the config's signal recency window. Per-config, from SignalFlags.
	FieldEMACrossAbove FilterField = "ema_9_cross_above_ema_21"
	FieldEMACrossBelow FilterField = "ema_9_cross_below_ema_21"

	// Weekly (1W) fields: the same metric or signal on the weekly bars. Each key is
	// exactly the key it is stored and returned under.
	FieldWeeklyEMA9    FilterField = "ema_9_1w"
	FieldWeeklyEMA21   FilterField = "ema_21_1w"
	FieldWeeklySMA50   FilterField = "sma_50_1w"
	FieldWeeklySMA200  FilterField = "sma_200_1w"
	FieldWeeklyRSI14   FilterField = "rsi_14_1w"
	FieldWeeklyRSIMA14 FilterField = "rsi_ma_14_1w"

	FieldHasBreakoutPotential1W  FilterField = "has_breakout_potential_1w"
	FieldHasBreakoutConfirmed1W  FilterField = "has_breakout_confirmed_1w"
	FieldHasBreakdownPotential1W FilterField = "has_breakdown_potential_1w"
	FieldHasBreakdownConfirmed1W FilterField = "has_breakdown_confirmed_1w"
	FieldHasBullishRSI1W         FilterField = "has_bullish_rsi_1w"
	FieldHasBearishRSI1W         FilterField = "has_bearish_rsi_1w"
	FieldRSICrossAboveMA1W       FilterField = "rsi_cross_above_ma_1w"
	FieldRSICrossBelowMA1W       FilterField = "rsi_cross_below_ma_1w"
	FieldEMACrossAbove1W         FilterField = "ema_9_cross_above_ema_21_1w"
	FieldEMACrossBelow1W         FilterField = "ema_9_cross_below_ema_21_1w"
)

// fieldKind is how a filter field's value compares.
type fieldKind uint8

const (
	kindInteger       fieldKind = iota + 1 // RS ranks, share volumes: >, >=, <, <=
	kindFloat                              // price, % change, vol×SMA, RSI: strict >, < only
	kindMovingAverage                      // EMA / SMA: float, compared only to price or another MA
	kindSignal                             // boolean flag: '=' only
)

// filterFields lists every valid filter key once, in wire order (the order
// ValidFilterFields reports), with how it compares.
var filterFields = []struct {
	field FilterField
	kind  fieldKind
}{
	{FieldRS1M, kindInteger},
	{FieldRS3M, kindInteger},
	{FieldRS6M, kindInteger},
	{FieldRS9M, kindInteger},
	{FieldRS52W, kindInteger},
	{FieldVolumeVsSMA, kindFloat},
	{FieldCurrentVolume, kindInteger},
	{FieldVolumeSMA20, kindInteger},
	{FieldCurrentPrice, kindFloat},
	{FieldPriceChangePct, kindFloat},
	{FieldEMA9, kindMovingAverage},
	{FieldEMA21, kindMovingAverage},
	{FieldSMA50, kindMovingAverage},
	{FieldSMA200, kindMovingAverage},
	{FieldRSI14, kindFloat},
	{FieldRSIMA14, kindFloat},
	{FieldHasBreakoutPotential, kindSignal},
	{FieldHasBreakoutConfirmed, kindSignal},
	{FieldHasBreakdownPotential, kindSignal},
	{FieldHasBreakdownConfirmed, kindSignal},
	{FieldHasBullishRSI, kindSignal},
	{FieldHasBearishRSI, kindSignal},
	{FieldRSICrossAboveMA, kindSignal},
	{FieldRSICrossBelowMA, kindSignal},
	{FieldEMACrossAbove, kindSignal},
	{FieldEMACrossBelow, kindSignal},
	{FieldWeeklyEMA9, kindMovingAverage},
	{FieldWeeklyEMA21, kindMovingAverage},
	{FieldWeeklySMA50, kindMovingAverage},
	{FieldWeeklySMA200, kindMovingAverage},
	{FieldWeeklyRSI14, kindFloat},
	{FieldWeeklyRSIMA14, kindFloat},
	{FieldHasBreakoutPotential1W, kindSignal},
	{FieldHasBreakoutConfirmed1W, kindSignal},
	{FieldHasBreakdownPotential1W, kindSignal},
	{FieldHasBreakdownConfirmed1W, kindSignal},
	{FieldHasBullishRSI1W, kindSignal},
	{FieldHasBearishRSI1W, kindSignal},
	{FieldRSICrossAboveMA1W, kindSignal},
	{FieldRSICrossBelowMA1W, kindSignal},
	{FieldEMACrossAbove1W, kindSignal},
	{FieldEMACrossBelow1W, kindSignal},
}

// fieldKinds indexes filterFields by key; a key absent here is not a valid field.
var fieldKinds = func() map[FilterField]fieldKind {
	m := make(map[FilterField]fieldKind, len(filterFields))
	for _, f := range filterFields {
		m[f.field] = f.kind
	}
	return m
}()

func isValidFilterField(f FilterField) bool {
	_, ok := fieldKinds[f]
	return ok
}

// NewFilterField creates a validated FilterField.
func NewFilterField(value string) (FilterField, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	field := FilterField(normalized)

	if !isValidFilterField(field) {
		return "", ErrInvalidFilterField
	}

	return field, nil
}

// ValidFilterFields returns all valid filter field names as strings.
func ValidFilterFields() []string {
	result := make([]string, len(filterFields))
	for i, f := range filterFields {
		result[i] = string(f.field)
	}
	return result
}

// String returns the string representation of the field.
func (f FilterField) String() string {
	return string(f)
}

// IsMovingAverage returns true if the field is a moving average, daily or weekly.
func (f FilterField) IsMovingAverage() bool {
	return fieldKinds[f] == kindMovingAverage
}

// IsPriceOrMA returns true if the field is the current price or a moving average
// — the set of fields allowed on either side of a field-vs-field comparison.
func (f FilterField) IsPriceOrMA() bool {
	return f == FieldCurrentPrice || f.IsMovingAverage()
}

// IsFloatValued reports whether the field's underlying metric is a continuous
// float: price, % change, the volume-vs-SMA ratio, the EMA/SMA moving averages,
// and the RSI / RSI smoothing values (daily and weekly). Such a value never lands
// exactly on a threshold, so these fields compare with strict >/< only.
// Integer-valued fields (RS ranks 1-99, raw share volumes) keep >=/<=.
func (f FilterField) IsFloatValued() bool {
	k := fieldKinds[f]
	return k == kindFloat || k == kindMovingAverage
}

// IsSignal returns true if the field is a signal type (boolean), daily or weekly.
func (f FilterField) IsSignal() bool {
	return fieldKinds[f] == kindSignal
}

// MarshalJSON implements json.Marshaler for FilterField.
func (f FilterField) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(f))
}

// UnmarshalJSON implements json.Unmarshaler for FilterField with validation.
func (f *FilterField) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	field, err := NewFilterField(s)
	if err != nil {
		return err
	}
	*f = field
	return nil
}
