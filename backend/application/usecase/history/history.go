// Package history serves the chart's scroll-back (GET /history): older bars with
// the same warmed-up indicator lines as /analyze. No analysis runs.
package history

import (
	"context"
	"errors"

	"backend/application/dto"
	"backend/application/port/inbound"
	"backend/application/port/outbound"
	appPrep "backend/application/usecase/analyze/prep"
	"backend/application/usecase/helper"
	marketvo "backend/domain/shared/valueobject/market"
)

var _ inbound.ChartHistoryLoader = (*UseCase)(nil)

// UseCase loads one older chunk of chart bars for the scroll-back, with the same
// warmed-up indicator lines as /analyze, so the chunk joins the chart seamlessly.
type UseCase struct {
	preparer *appPrep.Preparer
}

// NewUseCase creates the scroll-back use case on the same loader as /analyze.
func NewUseCase(preparer *appPrep.Preparer) *UseCase {
	return &UseCase{preparer: preparer}
}

// LoadHistory returns the chart bars inside q's window (typically the chunk just
// before the earliest bar the chart already shows). No data that far back — or a
// window before the market opened — yields an empty PriceHistory rather than an
// error, which the chart reads as "start of history reached".
func (uc *UseCase) LoadHistory(
	ctx context.Context,
	q marketvo.MarketDataQuery,
	configID string,
) (*dto.PriceHistoryResult, error) {
	// Same loader as /analyze: the chunk carries the same RSI and lines, and its
	// window never holds a bar after q's end, so it stays before the chart's earliest bar.
	prepared, err := uc.preparer.Prepare(ctx, q, configID)
	if errors.Is(err, outbound.ErrNoMarketData) {
		return &dto.PriceHistoryResult{PriceHistory: []dto.MarketDataDTO{}}, nil
	}
	if err != nil {
		return nil, err
	}

	rsiPeriod := int(prepared.Config.RSIPeriod)
	bars := helper.ChartBars(prepared.Warmup, prepared.Data, rsiPeriod)
	return &dto.PriceHistoryResult{PriceHistory: bars}, nil
}
