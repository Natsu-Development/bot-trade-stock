package metrics

import (
	"context"
	"time"

	"backend/application/dto"
	metricsservice "backend/domain/metrics/service"
	filtervo "backend/domain/shared/valueobject/filter"
)

// This file holds the screener read path over the published snapshot: Filter and
// GetCacheInfo. These never fetch — they read the lock-free snapshot refresh.go
// publishes.

// Filter returns the cached metrics matching the AND/OR/NOT filter for the given config
// — the screener READ path behind POST /stocks/filter. It loads the snapshot once,
// resolves the per-config signals for it (SignalComputeUseCase.Compute), then filters + projects
// each survivor into a ScreenerStock with its flags spliced on (the shared entry is
// never mutated). Unknown configID → ErrConfigNotFound; unpopulated cache →
// ErrCacheNotReady; a nil/empty filter returns the full view. The recompute/warm path is
// its sibling Recompute (orchestrator.go).
func (uc *UseCase) Filter(ctx context.Context, filter *filtervo.StockFilter, configID string) (*dto.StockMetricsResult, error) {
	// ONE snapshot for the whole request: the flags are computed for the same
	// publish the rows are read from (Compute returns ErrCacheNotReady when nil).
	snap := uc.snapshotStore.Load()
	signals, err := uc.signalsCompute.Compute(ctx, configID, snap)
	if err != nil {
		return nil, err
	}

	// Loop-invariant filter-active test hoisted out: a nil/empty filter projects every
	// ranked stock; otherwise Matches gates each.
	applyFilter := filter != nil && !filter.IsEmpty()
	out := make([]*dto.ScreenerStock, 0, len(snap.Ranked))
	for _, stock := range snap.Ranked {
		if applyFilter && !metricsservice.Matches(stock, filter, signals) {
			continue
		}
		// The shared stored metric (not copied) plus the config's flags for its symbol
		// (zero flags when the map is nil or the symbol absent).
		out = append(out, &dto.ScreenerStock{StockMetrics: stock, ScreenerSignals: signals[string(stock.Symbol)]})
	}

	return &dto.StockMetricsResult{
		TotalStocksAnalyzed: len(snap.Ranked),
		StocksMatching:      len(out),
		CalculatedAt:        snap.CachedAt,
		Stocks:              out,
	}, nil
}

// GetCacheInfo returns information about the current cache state.
func (uc *UseCase) GetCacheInfo() (cachedAt time.Time, totalStocks int, ok bool) {
	snap := uc.snapshotStore.Load()
	if snap == nil {
		return time.Time{}, 0, false
	}
	return snap.CachedAt, len(snap.Ranked), true
}
