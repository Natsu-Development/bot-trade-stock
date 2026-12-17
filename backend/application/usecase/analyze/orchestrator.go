package analyze

import (
	"context"
	"time"

	"backend/application/dto"
	"backend/application/port/inbound"
	appPrep "backend/application/usecase/analyze/prep"
	appRsi "backend/application/usecase/analyze/rsi"
	appTrendline "backend/application/usecase/analyze/trendline"
	"backend/application/usecase/helper"
	marketvo "backend/domain/shared/valueobject/market"

	"go.uber.org/zap"
)

var _ inbound.Analyzer = (*AnalyzeUseCase)(nil)

// AnalyzeUseCase serves GET /analyze: it runs the specialized analysis use cases
// (bullish/bearish RSI divergence, trendlines) on the window and returns them with
// the window's chart bars. Its input comes from the same Preparer as the alert jobs'.
type AnalyzeUseCase struct {
	preparer         *appPrep.Preparer
	bullishUsecase   *appRsi.BullishRSIUseCase
	bearishUsecase   *appRsi.BearishRSIUseCase
	trendlineUsecase *appTrendline.TrendlineUseCase
}

// NewAnalyzer creates the /analyze use case.
func NewAnalyzer(preparer *appPrep.Preparer) *AnalyzeUseCase {
	return &AnalyzeUseCase{
		preparer:         preparer,
		bullishUsecase:   appRsi.NewBullishRSIUseCase(),
		bearishUsecase:   appRsi.NewBearishRSIUseCase(),
		trendlineUsecase: appTrendline.NewTrendlineUseCase(),
	}
}

// Execute analyzes q's window and returns the divergences, trendlines and signals
// together with the window's chart bars (price_history).
func (uc *AnalyzeUseCase) Execute(
	ctx context.Context,
	q marketvo.MarketDataQuery,
	configID string,
) (*dto.AnalysisResult, error) {
	symbol := string(q.Symbol)
	startTime := time.Now()
	zap.L().Info("Starting analysis",
		zap.String("symbol", symbol),
		zap.String("configID", configID),
	)

	prepared, err := uc.preparer.Prepare(ctx, q, configID)
	if err != nil {
		return nil, err
	}

	bullishResult, err := uc.bullishUsecase.Execute(prepared)
	if err != nil {
		return nil, err
	}

	bearishResult, err := uc.bearishUsecase.Execute(prepared)
	if err != nil {
		return nil, err
	}

	support, resistance := uc.trendlineUsecase.Execute(prepared)

	// Combine results
	divergences := append(bullishResult, bearishResult...)
	trendlines := append(support.Trendlines, resistance.Trendlines...)
	signals := append(support.Signals, resistance.Signals...)
	rsiPeriod := int(prepared.Config.RSIPeriod)
	priceHistoryDTOs := helper.ChartBars(prepared.Warmup, prepared.Data, rsiPeriod)

	result := &dto.AnalysisResult{
		Symbol:       symbol,
		Divergences:  divergences,
		Trendlines:   trendlines,
		Signals:      signals,
		PriceHistory: priceHistoryDTOs,
		Timestamp:    time.Now(),
	}

	processingTime := time.Since(startTime)
	result.ProcessingTimeMs = processingTime.Milliseconds()

	zap.L().Info("Analysis completed",
		zap.String("symbol", symbol),
		zap.Duration("duration", processingTime),
		zap.Bool("bullish_divergence", len(bullishResult) > 0),
		zap.Bool("bearish_divergence", len(bearishResult) > 0),
		zap.Int("signals_count", len(signals)),
	)

	return result, nil
}
