package metrics

import (
	"context"
	"errors"
	"time"

	appservice "backend/application/service"
	metricsagg "backend/domain/metrics/aggregate"
	metricsservice "backend/domain/metrics/service"
	metricsvo "backend/domain/metrics/valueobject"
	marketvo "backend/domain/shared/valueobject/market"
)

// calculateDailyMetrics builds each stock's metrics from its daily bars: identity,
// RS period returns, the current price and the daily bar metrics. Stocks with fewer
// than MinDataPoints daily bars are left out; it fails if none is left.
// WeeklyBarMetrics stays zero until calculateWeeklyMetrics fills it.
func calculateDailyMetrics(
	ctx context.Context,
	calc *metricsservice.Calculator,
	stocks map[string]marketvo.StockInfo,
	daily map[string][]marketvo.MarketData,
) ([]*metricsagg.StockMetrics, error) {
	metrics := make([]*metricsagg.StockMetrics, 0, len(daily))
	for sym, bars := range daily {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(bars) < metricsvo.MinDataPoints {
			continue
		}
		info := stocks[sym]
		metrics = append(metrics, &metricsagg.StockMetrics{
			Symbol:        info.Symbol,
			Name:          info.Name,
			Exchange:      info.Exchange, // validated when the stock lister built info
			PeriodReturns: calc.CalculatePeriodReturns(bars),
			CurrentPrice:  bars[len(bars)-1].Close,
			BarMetrics:    calc.CalculateBaseMetrics(bars),
		})
	}
	if len(metrics) == 0 {
		return nil, errors.New("no stock has enough daily data")
	}
	return metrics, nil
}

// calculateWeeklyMetrics sets each stock's weekly (_1w) bar metrics from its weekly bars,
// in place (the metrics are not published yet). It walks metrics, not weekly, so a
// stock left out for too few daily bars never gets weekly metrics. A stock without
// weekly bars keeps the zero value.
func calculateWeeklyMetrics(
	ctx context.Context,
	calc *metricsservice.Calculator,
	metrics []*metricsagg.StockMetrics,
	weekly map[string][]marketvo.MarketData,
) error {
	for _, m := range metrics {
		if err := ctx.Err(); err != nil {
			return err
		}
		weeklyBars := weekly[string(m.Symbol)]
		m.WeeklyBarMetrics = calc.CalculateBaseMetrics(weeklyBars).AsWeekly()
	}
	return nil
}

// newSnapshot assembles a snapshot; Base and Ranked share the same pointers.
func newSnapshot(ranked []*metricsagg.StockMetrics, daily, weekly map[string][]marketvo.MarketData, at time.Time) *appservice.Snapshot {
	base := make(map[string]*metricsagg.StockMetrics, len(ranked))
	for _, m := range ranked {
		base[string(m.Symbol)] = m
	}
	return &appservice.Snapshot{Base: base, Ranked: ranked, Bars: daily, WeeklyBars: weekly, CachedAt: at}
}
