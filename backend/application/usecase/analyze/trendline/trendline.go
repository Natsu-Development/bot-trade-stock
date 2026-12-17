package trendline

import (
	"backend/application/dto"
	appPrep "backend/application/usecase/analyze/prep"
	analysisservice "backend/domain/analysis/service"
)

// TrendlineUseCase builds the price trendlines and their signals. Support and
// resistance lines share one max_lines cap, so both are built in one pass.
// Pure analysis use case: receives prepared data, no I/O.
type TrendlineUseCase struct{}

// NewTrendlineUseCase creates the trendline use case.
func NewTrendlineUseCase() *TrendlineUseCase {
	return &TrendlineUseCase{}
}

// Result is one line type's trendlines and the signals generated from them.
type Result struct {
	Trendlines []dto.TrendlineDTO
	Signals    []dto.SignalDTO
}

// Execute builds both trendline types once: the support lines with their
// breakdown signals, and the resistance lines with their breakout signals.
func (uc *TrendlineUseCase) Execute(prepared *appPrep.DataPrepare) (support, resistance Result) {
	// 1. Build both line types under the shared max_lines limit.
	supportLines, resistanceLines := analysisservice.BuildPriceTrendlines(
		prepared.Data,
		int(prepared.Config.PivotPeriod),
		prepared.Config.Trendline.MaxLines,
	)

	// 2. Generate each type's signals: breakdown from support, breakout from resistance.
	proximity := prepared.Config.Trendline.ProximityDecimal()
	breakdownSignals := analysisservice.GenerateSupportSignals(supportLines, prepared.Data, proximity)
	breakoutSignals := analysisservice.GenerateResistanceSignals(resistanceLines, prepared.Data, proximity)

	// 3. Map the lines and signals to DTOs.
	support = Result{
		Trendlines: dto.ToTrendlineDTOs(prepared.Data, supportLines),
		Signals:    dto.ToSignalDTOs(breakdownSignals),
	}
	resistance = Result{
		Trendlines: dto.ToTrendlineDTOs(prepared.Data, resistanceLines),
		Signals:    dto.ToSignalDTOs(breakoutSignals),
	}
	return support, resistance
}
