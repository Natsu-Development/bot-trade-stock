package prep

import (
	"context"
	"fmt"
	"slices"

	"backend/application/port/inbound"
	"backend/application/port/outbound"
	"backend/application/usecase/helper"
	configagg "backend/domain/config/aggregate"
	sharedservice "backend/domain/shared/service"
	marketvo "backend/domain/shared/valueobject/market"
)

// DataPrepare is the analysis input: the window bars carrying the RSI seeded over
// the warm-up (ADR-0010) and the trading config. Shared by the specialized
// analysis use cases; the chart lines read the same RSI (helper.ChartBars).
type DataPrepare struct {
	Symbol string
	Config *configagg.TradingConfig
	// Warmup is the history before the window, with its RSI. Analysis never reads
	// it; the chart lines start from it.
	Warmup []marketvo.MarketData
	// Data is the window bars (Index from 0) with their RSI.
	Data []marketvo.MarketData
}

// Preparer is the one market-data loader of GET /analyze, GET /history and the
// alert jobs, so all three read the same bars with the same RSI.
type Preparer struct {
	configManager     inbound.ConfigManager
	marketDataGateway outbound.MarketGateway
}

// NewPreparer creates a new Preparer.
func NewPreparer(
	configManager inbound.ConfigManager,
	marketDataGateway outbound.MarketGateway,
) *Preparer {
	return &Preparer{
		configManager:     configManager,
		marketDataGateway: marketDataGateway,
	}
}

// Prepare builds the analysis input: load the config, fetch q's window with its
// warm-up in ONE provider call, compute RSI once over warm-up + window. An empty
// window is an error wrapping outbound.ErrNoMarketData.
func (p *Preparer) Prepare(
	ctx context.Context,
	q marketvo.MarketDataQuery,
	configID string,
) (*DataPrepare, error) {
	symbol := string(q.Symbol)

	// 1. Load the trading config.
	config, err := p.configManager.GetConfig(ctx, configID)
	if err != nil {
		return nil, fmt.Errorf("failed to load trading configuration: %w", err)
	}

	// 2. Fetch the window and the warm-up history before it in one provider call.
	warmup, window, err := helper.FetchWithWarmup(ctx, p.marketDataGateway, q)
	if err != nil {
		return nil, err
	}
	if len(window) == 0 {
		return nil, fmt.Errorf("no price data available for %s: %w", symbol, outbound.ErrNoMarketData)
	}

	// 3. Compute RSI once (Wilder, config period) over warm-up + window, so it is
	// converged at the first window bar. The analysis and the chart lines both read
	// these values. Too few bars for RSI: it stays 0 (warm-up).
	rsiPeriod := int(config.RSIPeriod)
	all := slices.Concat(warmup, window)
	allWithRSI := sharedservice.CalculateRSI(all, rsiPeriod)
	if allWithRSI == nil {
		allWithRSI = all
	}

	// 4. Split back: the warm-up (for the chart lines) and the window (the analysis data).
	return &DataPrepare{
		Symbol: symbol,
		Config: config,
		Warmup: allWithRSI[:len(warmup)],
		Data:   allWithRSI[len(warmup):],
	}, nil
}
