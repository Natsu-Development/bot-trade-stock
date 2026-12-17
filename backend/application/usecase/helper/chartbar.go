// Package helper holds small helpers shared by the use cases.
package helper

import (
	"context"
	"fmt"

	"backend/application/dto"
	"backend/application/port/outbound"
	indicatorsvc "backend/domain/shared/service"
	marketvo "backend/domain/shared/valueobject/market"
)

// FetchWithWarmup fetches q's window together with the warm-up history before it
// in ONE provider call and splits them at the window start. The providers' request
// ends on q's end date (23:59:59 market time), so no bar after it comes back
// (ADR-0011). The warm-up lets the chart's indicator lines (ADR-0005) and the
// analysis RSI (ADR-0010) be fully formed at the window's first bar.
// Used by prep.Preparer.Prepare (GET /analyze and the alert jobs) and GET /history
// (older scroll-back chunks).
func FetchWithWarmup(
	ctx context.Context,
	gateway outbound.MarketGateway,
	q marketvo.MarketDataQuery,
) (warmup, window []marketvo.MarketData, err error) {
	// A window that ends before the market opened has no bars. Skip the provider
	// call: some providers reject the inverted range instead of answering "no data".
	if q.IsEmpty() {
		return nil, nil, fmt.Errorf("window ends before the market opened: %w", outbound.ErrNoMarketData)
	}

	// OverlayWarmupBars of history before the window, as an interval-scaled calendar span.
	lookback := marketvo.FetchSpanForBars(q.Interval, marketvo.OverlayWarmupBars)
	query := q.ExtendBack(lookback)
	bars, err := gateway.FetchData(ctx, query)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch stock data: %w", err)
	}

	warmup, window = marketvo.SplitAtDay(bars, q.StartDate)
	return warmup, window, nil
}

// ChartBars builds the chart bars for window: OHLCV plus the indicator lines (RSI,
// RSI-MA, MA50, MA200) over warmup+window, so they are fully formed at the first
// window bar; only the window bars are emitted. The bars already carry their RSI
// (prep.Preparer.Prepare), so the RSI line is the analysis RSI. No analysis runs here.
func ChartBars(warmup, window []marketvo.MarketData, rsiPeriod int) []dto.MarketDataDTO {
	all := make([]marketvo.MarketData, 0, len(warmup)+len(window))
	all = append(all, warmup...)
	all = append(all, window...)

	lines := indicatorsvc.ComputeIndicatorLines(all, rsiPeriod)
	windowLines := lines.Tail(len(warmup))
	return dto.ToMarketDataDTOs(window, windowLines)
}
