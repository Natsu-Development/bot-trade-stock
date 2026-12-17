package metrics

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"go.uber.org/zap"

	"backend/application/dto"
	appservice "backend/application/service"
	marketvo "backend/domain/shared/valueobject/market"
)

// fetchResult is the fetch phase's output: the equities and their bars per interval.
type fetchResult struct {
	stocks map[string]marketvo.StockInfo
	daily  map[string][]marketvo.MarketData
	weekly map[string][]marketvo.MarketData
}

// refresh runs the phases in order. The first error stops it: nothing is published
// and the previous snapshot stays live. Only called through Refresh (singleflight);
// ctx carries the job's STOCK_REFRESH_TIMEOUT_MINUTES, which bounds the whole run.
func (uc *UseCase) refresh(ctx context.Context) (*dto.StockMetricsResult, error) {
	start := time.Now()

	data, err := uc.fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("refresh: fetch: %w", err)
	}
	snap, err := uc.compute(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("refresh: compute: %w", err)
	}
	if err := uc.save(ctx, snap); err != nil {
		return nil, fmt.Errorf("refresh: save: %w", err)
	}
	uc.snapshotStore.Publish(snap)

	zap.L().Info("Stock refresh completed",
		zap.Int("equities", len(data.stocks)),
		zap.Int("daily_series", len(data.daily)),
		zap.Int("weekly_series", len(data.weekly)),
		zap.Int("ranked", len(snap.Ranked)),
		zap.Duration("duration", time.Since(start)))
	return &dto.StockMetricsResult{
		TotalStocksAnalyzed: len(data.stocks),
		StocksMatching:      len(snap.Ranked),
		CalculatedAt:        snap.CachedAt,
	}, nil
}

// fetch (phase 1) lists the equities, then fetches their daily bars, then their
// weekly bars. One interval at a time, so the whole refresh never has more than
// STOCK_REFRESH_CONCURRENCY provider calls in flight. The first error stops it.
func (uc *UseCase) fetch(ctx context.Context) (fetchResult, error) {
	stocks, err := listEquities(ctx, uc.lister)
	if err != nil {
		return fetchResult{}, err
	}
	symbols := slices.Collect(maps.Keys(stocks))

	daily, err := fetchBars(ctx, uc.gateway, symbols, marketvo.Interval1D, uc.cfg.WindowBars, uc.cfg.Concurrency)
	if err != nil {
		return fetchResult{}, err
	}
	weekly, err := fetchBars(ctx, uc.gateway, symbols, marketvo.Interval1W, uc.cfg.WindowBars, uc.cfg.Concurrency)
	if err != nil {
		return fetchResult{}, err
	}
	if len(weekly) == 0 {
		return fetchResult{}, errors.New("no weekly bars fetched") // never publish a snapshot without weekly data
	}
	return fetchResult{stocks: stocks, daily: daily, weekly: weekly}, nil
}

// compute (phase 2) builds the snapshot: every stock's daily metrics, then its
// weekly metrics, then the RS ranking across all stocks.
func (uc *UseCase) compute(ctx context.Context, data fetchResult) (*appservice.Snapshot, error) {
	metrics, err := calculateDailyMetrics(ctx, uc.calculator, data.stocks, data.daily)
	if err != nil {
		return nil, err
	}
	if err := calculateWeeklyMetrics(ctx, uc.calculator, metrics, data.weekly); err != nil {
		return nil, err
	}
	return newSnapshot(uc.calculator.RankAll(metrics), data.daily, data.weekly, time.Now()), nil
}

// save (phase 3) writes the metrics, then the daily and weekly bars, all stamped
// snap.CachedAt. It stops at the first failure.
func (uc *UseCase) save(ctx context.Context, snap *appservice.Snapshot) error {
	if err := uc.metricsRepo.Save(ctx, snap.Ranked, snap.CachedAt); err != nil {
		return fmt.Errorf("metrics: %w", err)
	}
	if err := uc.barsRepo.SaveBars(ctx, marketvo.Interval1D, snap.Bars, snap.CachedAt); err != nil {
		return fmt.Errorf("daily bars: %w", err)
	}
	if err := uc.barsRepo.SaveBars(ctx, marketvo.Interval1W, snap.WeeklyBars, snap.CachedAt); err != nil {
		return fmt.Errorf("weekly bars: %w", err)
	}
	return nil
}

// LoadFromDB publishes the last saved refresh at startup. Returns false when none
// is saved.
func (uc *UseCase) LoadFromDB(ctx context.Context) (bool, error) {
	metrics, at, err := uc.metricsRepo.LoadLatest(ctx)
	if err != nil {
		return false, fmt.Errorf("load stock metrics: %w", err)
	}
	if len(metrics) == 0 {
		return false, nil
	}
	daily := uc.loadBars(ctx, marketvo.Interval1D, at)
	weekly := uc.loadBars(ctx, marketvo.Interval1W, at)
	uc.snapshotStore.Publish(newSnapshot(metrics, daily, weekly, at))
	zap.L().Info("Loaded saved stock refresh",
		zap.Int("ranked", len(metrics)),
		zap.Int("daily_series", len(daily)),
		zap.Int("weekly_series", len(weekly)),
		zap.Time("calculated_at", at))
	return true, nil
}

// loadBars returns iv's saved bars when they were saved by the refresh stamped at;
// otherwise nil, so that interval's flags stay false until the next refresh.
func (uc *UseCase) loadBars(ctx context.Context, iv marketvo.Interval, at time.Time) map[string][]marketvo.MarketData {
	bars, savedAt, err := uc.barsRepo.LoadBars(ctx, iv)
	if err != nil {
		zap.L().Warn("Saved bars unreadable; flags stay false until the next refresh",
			zap.String("interval", string(iv)), zap.Error(err))
		return nil
	}
	if !savedAt.Equal(at) {
		return nil // absent, or saved by another refresh
	}
	return bars
}
