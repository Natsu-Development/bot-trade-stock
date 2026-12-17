package service

import (
	"sync/atomic"
	"time"

	metricsagg "backend/domain/metrics/aggregate"
	marketvo "backend/domain/shared/valueobject/market"
)

// Snapshot is the immutable, atomically-published view of the shared metrics
// pipeline: base metrics keyed by symbol, the RankAll-ordered slice for the
// screener's default display (same underlying pointers as Base), the raw bars
// Layer 2 recomputes signals from, plus the publish time. Published in one
// SnapshotStore.Publish so a single Load returns a self-consistent set (no
// Base/Bars/CachedAt mismatch). CachedAt is unique per publish and serves as the
// snapshot-identity stamp Layer 2 uses for its LRU freshness check. Immutable
// after publish — every field (and the maps/slices they hold) MUST be treated as
// read-only by callers.
type Snapshot struct {
	Base   map[string]*metricsagg.StockMetrics
	Ranked []*metricsagg.StockMetrics
	// Bars holds each symbol's daily bars, oldest first.
	Bars map[string][]marketvo.MarketData
	// WeeklyBars holds the weekly (1W) bars fetched by the same refresh as Bars and
	// published with the same CachedAt. A symbol absent here has no weekly data, so
	// its weekly flags are false. nil when the snapshot was reloaded at boot without
	// usable weekly bars.
	WeeklyBars map[string][]marketvo.MarketData
	CachedAt   time.Time
}

// SnapshotStore holds the single immutable Snapshot, published with ONE atomic
// swap per refresh and read lock-free by every consumer (the 15s watchlist tick,
// the screener, the Layer-2 signal/alert computes). The writer is the stock
// metrics refresh pipeline; the Layer-2 use cases share the SAME *SnapshotStore
// as readers. The pointed-to Snapshot is immutable after publish.
type SnapshotStore struct {
	current atomic.Pointer[Snapshot]
}

// NewSnapshotStore returns an empty store (Load returns nil until the first Publish).
func NewSnapshotStore() *SnapshotStore {
	return &SnapshotStore{}
}

// Publish atomically swaps in snap as the current snapshot. Publishes are
// serialized (boot load, then singleflight refresh), so each stamps a distinct
// CachedAt — the invariant Layer 2 relies on when it uses CachedAt as the
// snapshot-identity key for its LRU freshness check.
func (s *SnapshotStore) Publish(snap *Snapshot) {
	s.current.Store(snap)
}

// Load returns the current snapshot, or nil before the first Publish. The result
// is a self-consistent set from one atomic load; callers MUST treat it read-only.
func (s *SnapshotStore) Load() *Snapshot {
	return s.current.Load()
}
