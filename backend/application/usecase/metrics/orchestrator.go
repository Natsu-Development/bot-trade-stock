package metrics

import (
	"context"
	"time"

	"go.uber.org/zap"
	"golang.org/x/sync/singleflight"

	"backend/application/dto"
	"backend/application/port/inbound"
	"backend/application/port/outbound"
	appservice "backend/application/service"
	metricsservice "backend/domain/metrics/service"
)

// Package metrics owns the all-stock metrics universe via a single UseCase type,
// split across files by responsibility:
//   - orchestrator.go — UseCase type, constructor, public entry points (Refresh,
//     Recompute) and the config-change listener glue
//   - refresh.go — the refresh phases (fetch → compute → save → publish) and the
//     boot reload (LoadFromDB)
//   - fetch.go / metrics_compute.go — the work each phase delegates to
//   - screener.go — the screener read path (Filter)
//   - signals_compute.go / alerts_compute.go — the Layer-2 per-config computes
//
// 429 retry is handled at the HTTP transport layer (infrastructure/http.RetryTransport).

var (
	_ inbound.StockMetricsManager  = (*UseCase)(nil)
	_ inbound.ConfigChangeListener = (*UseCase)(nil)
)

// RefreshConfig holds the refresh settings, all required at startup. The whole
// refresh runs under the job's STOCK_REFRESH_TIMEOUT_MINUTES (the scheduler's ctx).
type RefreshConfig struct {
	WindowBars  int // ANALYSIS_WINDOW_BARS: bars per series, both intervals
	Concurrency int // STOCK_REFRESH_CONCURRENCY: provider calls in flight during the whole refresh
}

// UseCase owns the all-stock metrics snapshot: it is the snapshot's only writer
// (refresh and boot reload) and serves the screener read path. Per-config screener
// signals and watchlist alert levels are delegated to the two Layer-2 use cases.
// It implements inbound.StockMetricsManager and inbound.ConfigChangeListener.
type UseCase struct {
	gateway     outbound.MarketGateway
	lister      outbound.StockLister
	metricsRepo outbound.StockMetricsRepository
	barsRepo    outbound.StockBarsRepository
	calculator  *metricsservice.Calculator
	cfg         RefreshConfig

	// snapshotStore holds the single immutable snapshot (base + ranked + bars +
	// cachedAt), swapped atomically on publish and read lock-free by every consumer.
	snapshotStore *appservice.SnapshotStore

	// Layer-2 per-config computes:
	//   - signalsCompute resolves the screener's per-config signal flags (Filter calls it).
	//   - alertsCompute publishes the watchlist's alert levels, driven eagerly after each
	//     refresh and on config edit (the tick can't lazily recompute like Filter does).
	signalsCompute *SignalComputeUseCase
	alertsCompute  *AlertComputeUseCase

	// Ensures only one Refresh runs at a time; concurrent callers piggyback.
	refreshGroup singleflight.Group
}

// NewStockMetricsUseCase builds the metrics use case. All dependencies are required.
func NewStockMetricsUseCase(
	gateway outbound.MarketGateway,
	lister outbound.StockLister,
	metricsRepo outbound.StockMetricsRepository,
	barsRepo outbound.StockBarsRepository,
	snapshotStore *appservice.SnapshotStore,
	cfg RefreshConfig,
	signalsCompute *SignalComputeUseCase,
	alertsCompute *AlertComputeUseCase,
) *UseCase {
	return &UseCase{
		gateway:        gateway,
		lister:         lister,
		metricsRepo:    metricsRepo,
		barsRepo:       barsRepo,
		calculator:     metricsservice.NewCalculator(),
		cfg:            cfg,
		snapshotStore:  snapshotStore,
		signalsCompute: signalsCompute,
		alertsCompute:  alertsCompute,
	}
}

// OnConfigUpdated (inbound.ConfigChangeListener) recomputes the config's alert trendlines
// on save so the watchlist tick reflects the edit before the daily refresh. The screener
// signal cache needs no explicit bust — its LRU stamp keys on the config's UpdatedAt, so
// the next Compute misses the stale entry on its own.
func (uc *UseCase) OnConfigUpdated(ctx context.Context, configID string) error {
	return uc.alertsCompute.RecomputeForConfig(ctx, configID)
}

// Refresh runs the refresh phases (refresh.go: fetch → compute → save → publish), then
// eagerly recomputes per-config alert trendlines for the watchlist tick. The singleflight
// collapses concurrent callers into ONE run (followers get the leader's result). The
// eager alert recompute is best-effort (failure logged, never fails the refresh). Driven
// ONLY by the stock-refresh cron job; the HTTP path uses Recompute.
func (uc *UseCase) Refresh(ctx context.Context) (*dto.StockMetricsResult, error) {
	v, err, shared := uc.refreshGroup.Do("refresh", func() (any, error) {
		return uc.refresh(ctx)
	})
	if shared {
		zap.L().Info("Refresh request joined an in-flight run")
	}
	if err != nil {
		return nil, err
	}
	res := v.(*dto.StockMetricsResult)

	if rerr := uc.alertsCompute.RefreshAlertTrendline(ctx); rerr != nil {
		zap.L().Warn("eager alert-trendline recompute failed", zap.Error(rerr))
	}
	return res, nil
}

// Recompute refreshes BOTH per-config caches for configID from the cached snapshot bars
// (NO sweep): the screener SIGNAL cache (signalsCompute.Compute) and the watchlist
// ALERT-trendline cache (alertsCompute.RecomputeForConfig). Signals run FIRST so an
// unknown config_id (ErrConfigNotFound) or unpopulated cache (ErrCacheNotReady)
// short-circuits before alert work; the alert recompute no-ops when bars are still cold.
// Backs POST /stocks/recompute and returns the stamp and size of the snapshot it
// computed against (the screener read is its sibling Filter).
func (uc *UseCase) Recompute(ctx context.Context, configID string) (cachedAt time.Time, totalStocks int, err error) {
	snap := uc.snapshotStore.Load()
	if _, err = uc.signalsCompute.Compute(ctx, configID, snap); err != nil {
		return time.Time{}, 0, err
	}
	if err = uc.alertsCompute.RecomputeForConfig(ctx, configID); err != nil {
		return time.Time{}, 0, err
	}
	return snap.CachedAt, len(snap.Ranked), nil
}
