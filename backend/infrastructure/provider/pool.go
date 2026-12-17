package provider

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"backend/application/port/outbound"
	"backend/infrastructure/provider/contract"
	_ "backend/infrastructure/provider/sources"

	marketvo "backend/domain/shared/valueobject/market"

	"go.uber.org/zap"
)

// ProviderPool implements MarketDataGateway with round-robin selection.
type ProviderPool struct {
	providers []*WrappedProvider
	primary   string
	rrIndex   uint32 // shared round-robin rotation slot (wraps safely)
}

// Verify interface compliance at compile time.
var _ outbound.MarketGateway = (*ProviderPool)(nil)
var _ outbound.StockLister = (*ProviderPool)(nil)

// NewProviderPool creates a new provider pool.
func NewProviderPool(providers []*WrappedProvider, primary string) (*ProviderPool, error) {
	// Validate primary provider exists
	for _, p := range providers {
		if p.Name() == primary {
			zap.L().Info("Provider pool initialized",
				zap.Int("provider_count", len(providers)),
				zap.String("primary_provider", primary),
			)

			return &ProviderPool{
				providers: providers,
				primary:   primary,
				rrIndex:   0,
			}, nil
		}
	}
	return nil, fmt.Errorf("primary provider %q not found in provider pool", primary)
}

// FetchData fetches stock data, trying each healthy provider once in round-robin
// order (see fetchOrder) until one returns bars.
func (p *ProviderPool) FetchData(ctx context.Context, q marketvo.MarketDataQuery) ([]marketvo.MarketData, error) {
	order := p.fetchOrder()

	// Stays true only while every provider asked answered "no data"; then nothing
	// exists for the query as far as the pool can tell — wrap ErrNoMarketData. An
	// unhealthy provider skipped by fetchOrder is never asked again until a restart,
	// so it must not turn a real no-data answer into a failure. Any provider error
	// makes it a plain (retryable) error.
	allNoData := true
	for _, idx := range order {
		result, err := p.providers[idx].FetchObserved(ctx, q)
		if err == nil {
			return result, nil
		}
		if errors.Is(err, contract.ErrNoData) {
			continue // provider is healthy, it just has no bars: try the next one without logging
		}
		allNoData = false
		zap.L().Error("Provider failed",
			zap.String("provider", p.providers[idx].Name()),
			zap.String("symbol", string(q.Symbol)),
			zap.Error(err),
		)
	}

	if allNoData && len(order) > 0 {
		return nil, fmt.Errorf("no provider has data for symbol %s: %w", q.Symbol, outbound.ErrNoMarketData)
	}
	return nil, fmt.Errorf("all providers failed for symbol %s", q.Symbol)
}

// ListAllStocks lists all stocks using the primary provider.
func (p *ProviderPool) ListAllStocks(ctx context.Context) ([]marketvo.StockInfo, error) {
	// Use primary provider for stock listing
	for _, wp := range p.providers {
		if wp.Name() == p.primary {
			// Type assertion to check if provider supports StockLister
			lister, ok := wp.source.(outbound.StockLister)
			if !ok {
				return nil, fmt.Errorf("primary provider %q does not support ListAllStocks", wp.Name())
			}
			return lister.ListAllStocks(ctx)
		}
	}
	return nil, fmt.Errorf("primary provider %q not found", p.primary)
}

// fetchOrder returns the provider indices one FetchData call tries: every healthy
// provider once, in round-robin order from the next shared rotation slot, or just
// the primary when none is healthy. The rotation slot is taken once per call, so
// concurrent calls spread the load without making each other skip or repeat a
// provider.
func (p *ProviderPool) fetchOrder() []int {
	n := len(p.providers)
	if n == 0 {
		return nil
	}

	start := int((atomic.AddUint32(&p.rrIndex, 1) - 1) % uint32(n))
	order := make([]int, 0, n)
	for i := 0; i < n; i++ {
		idx := (start + i) % n
		if p.providers[idx].IsHealthy() {
			order = append(order, idx)
		}
	}
	if len(order) > 0 {
		return order
	}

	// All unhealthy - try the primary alone.
	for i, wp := range p.providers {
		if wp.Name() == p.primary {
			return []int{i}
		}
	}
	return []int{0}
}
