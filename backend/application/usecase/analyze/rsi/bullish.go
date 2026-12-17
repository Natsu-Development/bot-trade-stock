package rsi

import (
	"backend/application/dto"
	appPrep "backend/application/usecase/analyze/prep"
	analysisservice "backend/domain/analysis/service"
)

// BullishRSIUseCase detects bullish RSI divergences.
// Pure analysis use case - receives prepared data, no I/O dependencies.
// Used by BullishRSIJob for targeted bullish divergence detection.
type BullishRSIUseCase struct{}

// NewBullishRSIUseCase creates a new bullish RSI use case.
func NewBullishRSIUseCase() *BullishRSIUseCase {
	return &BullishRSIUseCase{}
}

// Execute performs bullish divergence analysis on prepared data.
// Pure analysis - no I/O, receives prepared data directly.
func (uc *BullishRSIUseCase) Execute(prepared *appPrep.DataPrepare) ([]dto.DivergenceDTO, error) {
	divergences := analysisservice.FindBullishDivergences(
		prepared.Data,
		prepared.Config.Divergence.RangeMin,
		prepared.Config.Divergence.RangeMax,
	)
	return dto.ToDivergenceDTOs(divergences), nil
}
