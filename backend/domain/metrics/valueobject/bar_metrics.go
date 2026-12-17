package valueobject

// BarMetrics is what one interval's bars say on the latest bar, stored under the
// daily screener keys. The same calculation (Calculator.CalculateBaseMetrics) runs
// on daily and on weekly bars; the weekly result is stored as WeeklyBarMetrics. A
// moving average without enough bars is 0; the RSI values are nil until formed (a
// real RSI can be 0, after an unbroken decline).
type BarMetrics struct {
	PriceChangePct float64 `json:"price_change_pct" bson:"price_change_pct"` // % change vs the previous bar's close
	CurrentVolume  int64   `json:"current_volume" bson:"current_volume"`     // latest bar's volume
	VolumeSMA20    int64   `json:"volume_sma20" bson:"volume_sma20"`         // mean volume of the 20 bars before the latest
	VolumeVsSMA    float64 `json:"volume_vs_sma" bson:"volume_vs_sma"`       // % the latest volume is above VolumeSMA20

	EMA9   float64 `json:"ema_9" bson:"ema_9"`
	EMA21  float64 `json:"ema_21" bson:"ema_21"`
	SMA50  float64 `json:"sma_50" bson:"sma_50"`
	SMA200 float64 `json:"sma_200" bson:"sma_200"`

	// Wilder RSI(14) and its EMA(14) smoothing line. No omitempty: nil is written as
	// JSON and BSON null, and a missing key decodes to nil.
	RSI14   *float64 `json:"rsi_14" bson:"rsi_14"`
	RSIMA14 *float64 `json:"rsi_ma_14" bson:"rsi_ma_14"`
}

// WeeklyBarMetrics is BarMetrics computed on the weekly bars, stored under the
// weekly screener keys (each daily key + "_1w"). Its fields must stay identical to
// BarMetrics (same names, types and order), so AsWeekly can convert one into the
// other; the compiler rejects AsWeekly the moment the two types differ.
type WeeklyBarMetrics struct {
	PriceChangePct float64 `json:"price_change_pct_1w" bson:"price_change_pct_1w"`
	CurrentVolume  int64   `json:"current_volume_1w" bson:"current_volume_1w"`
	VolumeSMA20    int64   `json:"volume_sma20_1w" bson:"volume_sma20_1w"`
	VolumeVsSMA    float64 `json:"volume_vs_sma_1w" bson:"volume_vs_sma_1w"`

	EMA9   float64 `json:"ema_9_1w" bson:"ema_9_1w"`
	EMA21  float64 `json:"ema_21_1w" bson:"ema_21_1w"`
	SMA50  float64 `json:"sma_50_1w" bson:"sma_50_1w"`
	SMA200 float64 `json:"sma_200_1w" bson:"sma_200_1w"`

	RSI14   *float64 `json:"rsi_14_1w" bson:"rsi_14_1w"`
	RSIMA14 *float64 `json:"rsi_ma_14_1w" bson:"rsi_ma_14_1w"`
}

// AsWeekly returns these values under the weekly (_1w) keys: how a
// CalculateBaseMetrics result computed on weekly bars is stored.
func (b BarMetrics) AsWeekly() WeeklyBarMetrics { return WeeklyBarMetrics(b) }
