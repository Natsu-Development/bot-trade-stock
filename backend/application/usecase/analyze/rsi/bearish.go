package rsi

import (
	"backend/application/dto"
	appPrep "backend/application/usecase/analyze/prep"
	analysisservice "backend/domain/analysis/service"
)

// BearishRSIUseCase detects bearish RSI divergences.
// Pure analysis use case - receives prepared data, no I/O dependencies.
// Used by BearishRSIJob for targeted bearish divergence detection.
type BearishRSIUseCase struct{}

// NewBearishRSIUseCase creates a new bearish RSI use case.
func NewBearishRSIUseCase() *BearishRSIUseCase {
	return &BearishRSIUseCase{}
}

// Execute performs bearish divergence analysis on prepared data.
// Pure analysis - no I/O, receives prepared data directly.
func (uc *BearishRSIUseCase) Execute(prepared *appPrep.DataPrepare) ([]dto.DivergenceDTO, error) {
	divergences := analysisservice.FindBearishDivergences(
		prepared.Data,
		prepared.Config.Divergence.RangeMin,
		prepared.Config.Divergence.RangeMax,
	)
	return dto.ToDivergenceDTOs(divergences), nil
}
