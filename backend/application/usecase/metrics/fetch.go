package metrics

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sync/errgroup"

	"backend/application/port/outbound"
	marketvo "backend/domain/shared/valueobject/market"
)

// listEquities returns the listed equities by symbol (no warrants, bonds or TD codes).
func listEquities(ctx context.Context, lister outbound.StockLister) (map[string]marketvo.StockInfo, error) {
	all, err := lister.ListAllStocks(ctx)
	if err != nil {
		return nil, fmt.Errorf("list stocks: %w", err)
	}
	equities := make(map[string]marketvo.StockInfo, len(all))
	for _, s := range all {
		if s.Symbol.IsEquity() {
			equities[string(s.Symbol)] = s
		}
	}
	return equities, nil
}

// fetchBars fetches one interval's bars for every symbol, with at most concurrency
// calls in flight. A symbol no provider has data for is left out. Any other error
// cancels the remaining calls and is returned.
func fetchBars(
	ctx context.Context,
	gateway outbound.MarketGateway,
	symbols []string,
	iv marketvo.Interval,
	windowBars, concurrency int,
) (map[string][]marketvo.MarketData, error) {
	span := marketvo.FetchSpanForBars(iv, windowBars)
	series := make([][]marketvo.MarketData, len(symbols)) // series[i] belongs to symbols[i]; each goroutine writes only its own slot

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(concurrency)
	for i, sym := range symbols {
		g.Go(func() error {
			if err := gctx.Err(); err != nil {
				return err // already failed or timed out: don't call the providers
			}
			q, err := marketvo.NewMarketDataQuery(sym, "", string(iv), span)
			if err != nil {
				return fmt.Errorf("%s %s: %w", sym, iv, err)
			}
			bars, err := gateway.FetchData(gctx, q)
			if errors.Is(err, outbound.ErrNoMarketData) {
				return nil // no provider has this series: left out
			}
			if err != nil {
				if ctxErr := gctx.Err(); ctxErr != nil {
					err = ctxErr // the providers failed because the fetch was cancelled or timed out
				}
				return fmt.Errorf("%s %s: %w", sym, iv, err)
			}
			series[i] = bars
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	out := make(map[string][]marketvo.MarketData, len(symbols))
	for i, bars := range series {
		if len(bars) > 0 {
			out[symbols[i]] = bars
		}
	}
	return out, nil
}
