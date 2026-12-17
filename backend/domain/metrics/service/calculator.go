// Package service provides stock metrics calculation service.
package service

import (
	"math"
	"sort"

	metricsagg "backend/domain/metrics/aggregate"
	metricsvo "backend/domain/metrics/valueobject"
	indicatorsvc "backend/domain/shared/service"
	marketvo "backend/domain/shared/valueobject/market"
)

// Calculator calculates stock metrics including RS ratings.
type Calculator struct{}

// NewCalculator creates a new stock metrics calculator.
func NewCalculator() *Calculator {
	return &Calculator{}
}

// periodConfig defines ranking configuration for a single period.
type periodConfig struct {
	getValue      func(*metricsagg.StockMetrics) float64
	hasData       func(*metricsagg.StockMetrics) bool
	setPercentile func(*metricsagg.StockMetrics, int)
}

// periodRankingConfigs defines all periods to rank.
var periodRankingConfigs = []periodConfig{
	{
		getValue:      func(s *metricsagg.StockMetrics) float64 { return s.PeriodReturns.P1 },
		hasData:       func(s *metricsagg.StockMetrics) bool { return s.PeriodReturns.P1 != 0 },
		setPercentile: func(s *metricsagg.StockMetrics, p int) { s.RS1M = p },
	},
	{
		getValue:      func(s *metricsagg.StockMetrics) float64 { return s.PeriodReturns.P3 },
		hasData:       func(s *metricsagg.StockMetrics) bool { return s.PeriodReturns.P3 != 0 },
		setPercentile: func(s *metricsagg.StockMetrics, p int) { s.RS3M = p },
	},
	{
		getValue:      func(s *metricsagg.StockMetrics) float64 { return s.PeriodReturns.P6 },
		hasData:       func(s *metricsagg.StockMetrics) bool { return s.PeriodReturns.P6 != 0 },
		setPercentile: func(s *metricsagg.StockMetrics, p int) { s.RS6M = p },
	},
	{
		getValue:      func(s *metricsagg.StockMetrics) float64 { return s.PeriodReturns.P9 },
		hasData:       func(s *metricsagg.StockMetrics) bool { return s.PeriodReturns.P9 != 0 },
		setPercentile: func(s *metricsagg.StockMetrics, p int) { s.RS9M = p },
	},
	{
		getValue:      func(s *metricsagg.StockMetrics) float64 { return s.PeriodReturns.P12 },
		hasData:       func(s *metricsagg.StockMetrics) bool { return s.PeriodReturns.P12 != 0 },
		setPercentile: func(s *metricsagg.StockMetrics, p int) { s.RS52W = p },
	},
}

// CalculateBaseMetrics computes the bar metrics on the latest of bars, for any
// interval. A moving average without enough bars is 0; RSI values are nil until
// formed. Empty bars give the zero value.
func (c *Calculator) CalculateBaseMetrics(bars []marketvo.MarketData) metricsvo.BarMetrics {
	if len(bars) == 0 {
		return metricsvo.BarMetrics{}
	}
	volume, volumeSMA := volumeSMA20(bars)
	rsi := calculateRSIMetrics(bars)
	closes := marketvo.FieldClose.ValuesFrom(bars)
	last := len(bars) - 1
	return metricsvo.BarMetrics{
		PriceChangePct: priceChangePct(bars),
		CurrentVolume:  volume,
		VolumeSMA20:    volumeSMA,
		VolumeVsSMA:    volumeVsSMA(volume, volumeSMA),
		EMA9:           indicatorsvc.EMASeries(closes, marketvo.EMAFastPeriod)[last],
		EMA21:          indicatorsvc.EMASeries(closes, marketvo.EMASlowPeriod)[last],
		SMA50:          indicatorsvc.SMASeries(closes, marketvo.MA50Period)[last],
		SMA200:         indicatorsvc.SMASeries(closes, marketvo.MA200Period)[last],
		RSI14:          rsi.rsi,
		RSIMA14:        rsi.rsiMA,
	}
}

// CalculatePeriodReturns returns the price ratio over each RS period (1.25 = +25%),
// or 0 for a period longer than the history. Daily bars only: periods count
// trading days.
func (c *Calculator) CalculatePeriodReturns(daily []marketvo.MarketData) metricsvo.PeriodReturns {
	n := len(daily)
	ratio := func(p metricsvo.Period) float64 {
		if n < p.TradingDays {
			return 0
		}
		return roundTo4Decimals(priceRatio(daily[n-p.TradingDays].Close, daily[n-1].Close))
	}
	return metricsvo.PeriodReturns{
		P1:  ratio(metricsvo.Period1M),
		P3:  ratio(metricsvo.Period3M),
		P6:  ratio(metricsvo.Period6M),
		P9:  ratio(metricsvo.Period9M),
		P12: ratio(metricsvo.Period52W),
	}
}

// volumeVsSMA is how far the latest volume is above its 20-bar average, in percent
// (50 means 50% above); 0 when there is no average.
func volumeVsSMA(current, sma int64) float64 {
	if sma == 0 {
		return 0
	}
	return float64(current-sma) / float64(sma) * 100
}

// priceChangePct is the latest close's change vs the previous bar's close, in percent.
func priceChangePct(bars []marketvo.MarketData) float64 {
	n := len(bars)
	if n < 2 || bars[n-2].Close <= 0 {
		return 0
	}
	prev := bars[n-2].Close
	return roundTo4Decimals((bars[n-1].Close - prev) / prev * 100)
}

// rsiMetrics is the latest RSI(14) and its EMA(14) smoothing line. Both are nil
// until both lines are formed on the latest bar.
type rsiMetrics struct {
	rsi, rsiMA *float64
}

// calculateRSIMetrics returns the latest RSI(14) and its EMA(14) smoothing line,
// or both nil when the smoothing line is not formed yet on the latest bar.
// Readiness is decided by bar index, not by a 0 value: after an unbroken decline
// RSI is legitimately exactly 0 (and so is its EMA), which is a pointer to 0.
func calculateRSIMetrics(priceHistory []marketvo.MarketData) rsiMetrics {
	withRSI := indicatorsvc.CalculateRSI(priceHistory, metricsvo.RSI14)
	n := len(withRSI)
	if n == 0 || n-1 < indicatorsvc.RSISmoothingStart(metricsvo.RSI14) {
		return rsiMetrics{}
	}

	ma := indicatorsvc.RSISmoothingSeries(withRSI, metricsvo.RSI14)
	rsi, rsiMA := withRSI[n-1].RSI, ma[n-1]
	return rsiMetrics{rsi: &rsi, rsiMA: &rsiMA}
}

// volumeSMA20 returns the latest bar's volume and the mean volume of the
// VolumeSMAPeriod bars before it. With fewer bars than that, every bar is
// averaged, the latest included; with exactly VolumeSMAPeriod bars the ones
// before the latest are averaged. bars must not be empty.
func volumeSMA20(bars []marketvo.MarketData) (current, sma int64) {
	n := len(bars)
	window := bars
	if n >= metricsvo.VolumeSMAPeriod {
		window = bars[max(0, n-1-metricsvo.VolumeSMAPeriod) : n-1]
	}
	var sum int64
	for _, b := range window {
		sum += b.Volume
	}
	return bars[n-1].Volume, sum / int64(len(window))
}

// RankAll assigns percentile ratings (1-99) based on relative position among all stocks.
// Higher price ratio = better rank = higher percentile.
// Stocks without enough data for a period (return = 0) get RS = 0 for that period.
// Returns the metrics sorted by RS1M (best first).
func (c *Calculator) RankAll(metrics []*metricsagg.StockMetrics) []*metricsagg.StockMetrics {
	if len(metrics) == 0 {
		return metrics
	}

	// Rank by each period using configuration
	for _, cfg := range periodRankingConfigs {
		rankByFieldFiltered(metrics, cfg.getValue, cfg.hasData, cfg.setPercentile)
	}

	// Sort by RS1M for final output (best first)
	sort.Slice(metrics, func(i, j int) bool {
		return metrics[i].RS1M > metrics[j].RS1M
	})

	return metrics
}

// rankByFieldFiltered assigns percentile ratings based on relative position.
// Only ranks stocks that pass the hasData filter. Stocks without data get 0.
// Formula: percentile = 99 - (rank / total) * 98
// Top stock gets 99, bottom gets 1.
func rankByFieldFiltered(
	metrics []*metricsagg.StockMetrics,
	getValue func(*metricsagg.StockMetrics) float64,
	hasData func(*metricsagg.StockMetrics) bool,
	setPercentile func(*metricsagg.StockMetrics, int),
) {
	// Filter to only stocks with data for this period
	var validIndices []int
	for i, s := range metrics {
		if hasData(s) {
			validIndices = append(validIndices, i)
		} else {
			// No data for this period, set to 0
			setPercentile(s, 0)
		}
	}

	if len(validIndices) == 0 {
		return
	}

	totalStocks := len(validIndices)

	// Sort valid indices by value descending (higher = better)
	sort.Slice(validIndices, func(i, j int) bool {
		return getValue(metrics[validIndices[i]]) > getValue(metrics[validIndices[j]])
	})

	// Assign percentile ratings based on rank position
	for rank, idx := range validIndices {
		var percentile int
		if totalStocks == 1 {
			percentile = 99
		} else {
			// percentile = 99 - (rank / total) * 98
			// Rank 0 → 99, Rank (total-1) → 1
			percentile = 99 - int(float64(rank)*98/float64(totalStocks-1))
		}

		// Ensure bounds
		if percentile > 99 {
			percentile = 99
		}
		if percentile < 1 {
			percentile = 1
		}

		setPercentile(metrics[idx], percentile)
	}
}

// priceRatio computes the price ratio between end and start prices.
// Returns 1.73 for 73% gain from start to end.
func priceRatio(startPrice, endPrice float64) float64 {
	if startPrice == 0 {
		return 1 // neutral ratio if no start price
	}
	return endPrice / startPrice
}

// roundTo4Decimals rounds a float to 4 decimal places.
func roundTo4Decimals(val float64) float64 {
	return math.Round(val*10000) / 10000
}
