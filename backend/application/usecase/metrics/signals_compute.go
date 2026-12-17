package metrics

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"sync"

	"backend/application/port/inbound"
	"backend/application/port/outbound"
	appservice "backend/application/service"
	analysissvc "backend/domain/analysis/service"
	analysisvo "backend/domain/analysis/valueobject"
	configagg "backend/domain/config/aggregate"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

// SignalComputeUseCase computes per-config screener signals (daily and weekly
// flags) over a snapshot's bars. It is provider-free (pure CPU over
// already-fetched bars). Identical requests (same config, same snapshot) collapse
// via singleflight, and results are cached in a two-part-stamped LRU.
type SignalComputeUseCase struct {
	configRepo   outbound.ConfigRepository
	cache        *appservice.SignalFlagsStore
	computeGroup singleflight.Group
}

// NewSignalComputeUseCase builds the screener-flags use case; lruSize caps the
// per-config screener cache.
func NewSignalComputeUseCase(configRepo outbound.ConfigRepository, lruSize int) (*SignalComputeUseCase, error) {
	cache, err := appservice.NewSignalFlagsStore(lruSize)
	if err != nil {
		return nil, fmt.Errorf("init signal-flags store: %w", err)
	}
	return &SignalComputeUseCase{configRepo: configRepo, cache: cache}, nil
}

// Compute returns the per-config signals (daily and weekly) for every symbol of
// snap: the snapshot the caller reads its rows from, so the flags and the rows
// always come from the same publish. An unknown config_id returns
// ErrConfigNotFound (checked first; nothing is computed or cached), and a nil
// snap (nothing published yet) returns ErrCacheNotReady. A fresh LRU entry is
// served as is; otherwise one compute per (config, snapshot) runs under
// singleflight and is cached.
func (uc *SignalComputeUseCase) Compute(ctx context.Context, configID string, snap *appservice.Snapshot) (map[string]analysisvo.ScreenerSignals, error) {
	cfg, err := uc.configRepo.GetByID(ctx, configID)
	if err != nil {
		return nil, err
	}
	if snap == nil {
		return nil, inbound.ErrCacheNotReady
	}
	if sigs, hit := uc.cache.Get(configID, snap.CachedAt, cfg.UpdatedAt); hit {
		return sigs, nil
	}

	key := configID + "@" + strconv.FormatInt(snap.CachedAt.UnixNano(), 10) + "@" + strconv.FormatInt(cfg.UpdatedAt.UnixNano(), 10)
	v, _, _ := uc.computeGroup.Do(key, func() (any, error) {
		// A flight that just finished may have filled the cache already.
		if sigs, hit := uc.cache.Get(configID, snap.CachedAt, cfg.UpdatedAt); hit {
			return sigs, nil
		}
		sigs := computeAll(snap, cfg)
		uc.cache.Put(configID, snap.CachedAt, cfg.UpdatedAt, sigs)
		return sigs, nil
	})
	return v.(map[string]analysisvo.ScreenerSignals), nil
}

// computeAll computes every daily symbol's flags under cfg: the daily flags from
// its daily bars and the weekly flags from its weekly bars (all false when it has
// none). The symbol fan-out is bounded at NumCPU.
func computeAll(snap *appservice.Snapshot, cfg *configagg.TradingConfig) map[string]analysisvo.ScreenerSignals {
	out := make(map[string]analysisvo.ScreenerSignals, len(snap.Bars))
	var mu sync.Mutex
	var g errgroup.Group
	g.SetLimit(runtime.NumCPU())
	for sym, daily := range snap.Bars {
		g.Go(func() error {
			s := analysisvo.ScreenerSignals{
				SignalFlags:       analysissvc.ComputeSignalFlags(daily, cfg),
				WeeklySignalFlags: analysissvc.ComputeSignalFlags(snap.WeeklyBars[sym], cfg).AsWeekly(),
			}
			mu.Lock()
			out[sym] = s
			mu.Unlock()
			return nil
		})
	}
	_ = g.Wait()
	return out
}
