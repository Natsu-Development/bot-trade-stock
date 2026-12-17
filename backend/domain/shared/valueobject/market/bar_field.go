package market

// BarField selects one value of a bar (High, Low, Close or RSI). It lives in the
// shared kernel so every consumer reads bar values the same way: pivot detection
// (trendlines, RSI divergence) and indicator series (moving averages, RSI
// smoothing).
type BarField int

const (
	FieldHigh  BarField = iota // Use price High
	FieldLow                   // Use price Low
	FieldClose                 // Use price Close
	FieldRSI                   // Use RSI value
)

// ValueFrom extracts the field value from MarketData.
// Returns the corresponding value (High, Low, Close, or RSI) for this field type.
func (f BarField) ValueFrom(data MarketData) float64 {
	switch f {
	case FieldHigh:
		return data.High
	case FieldLow:
		return data.Low
	case FieldClose:
		return data.Close
	case FieldRSI:
		return data.RSI
	default:
		return 0
	}
}

// ValuesFrom extracts the field value of every bar, preserving order, e.g.
// FieldClose.ValuesFrom(bars) is the close-price series.
func (f BarField) ValuesFrom(data []MarketData) []float64 {
	out := make([]float64, len(data))
	for i, d := range data {
		out[i] = f.ValueFrom(d)
	}
	return out
}
