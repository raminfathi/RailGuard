package services

import (
	"fmt"
	"math"
	"railguard/internal/core/domain"
	"railguard/internal/core/ports"
)

type BrakeCalculatorService struct {
	ruleRepo ports.RuleRepository
}

func NewBrakeCalculatorService(repo ports.RuleRepository) *BrakeCalculatorService {
	return &BrakeCalculatorService{ruleRepo: repo}
}

// CalculateTrainParameters computes train weight, braking performance, and maximum safe speed.
func (s *BrakeCalculatorService) CalculateTrainParameters(
	locos []domain.Locomotive,
	wagons []domain.SelectedWagon,
	slope int,
) (*domain.CalculationResult, *domain.Train, error) {

	if slope < 0 {
		return nil, nil, fmt.Errorf("track slope cannot be negative (%d)", slope)
	}

	train := &domain.Train{
		Locomotives: locos,
		Wagons:      make([]domain.SelectedWagon, len(wagons)),
	}
	var warnings []string

	// 1. Aggregate Locomotives
	for _, loco := range locos {
		train.TotalWeight += loco.Weight
		train.TotalBrake += loco.BrakeWeight
		train.TotalLength += loco.EffectiveLength()
		train.AxleCount += loco.EffectiveAxles()
	}

	// 2. Aggregate Wagons (recalculate effective values defensively)
	missingLengthCount := 0
	for i, w := range wagons {
		w.RecalculateEffective()
		train.Wagons[i] = w

		train.TotalWeight += w.EffectiveWeight
		train.TotalBrake += w.EffectiveBrakeWeight
		train.TotalHandBrake += w.EffectiveHandBrakeWeight()
		train.TotalLength += w.WagonSpec.Length
		train.AxleCount += w.WagonSpec.Axles

		if !w.IsMainBrakeHealthy {
			train.BrokenBrakeCount++
		}
		if w.WagonSpec.Length <= 0 {
			missingLengthCount++
		}
	}

	if missingLengthCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d wagon(s) have missing length in registry; total length may be underestimated.", missingLengthCount))
	}
	if train.BrokenBrakeCount > 0 {
		warnings = append(warnings, fmt.Sprintf("%d wagon(s) have isolated/broken air brakes.", train.BrokenBrakeCount))
	}

	if train.TotalWeight <= 0 {
		return &domain.CalculationResult{
			IsSafe:   false,
			Message:  "Train has zero weight. Add at least one locomotive or wagon.",
			Warnings: warnings,
		}, train, nil
	}

	// 3. Brake Percentages (round down for fail-safe margin)
	brakePercentage := int(math.Floor((train.TotalBrake / train.TotalWeight) * 100.0))
	handBrakePercentage := int(math.Floor((train.TotalHandBrake / train.TotalWeight) * 100.0))

	if slope > 30 {
		return &domain.CalculationResult{
			BrakePercentage:     brakePercentage,
			HandBrakePercentage: handBrakePercentage,
			MaxSpeed:            0,
			IsSafe:              false,
			Message:             fmt.Sprintf("Track slope %d‰ exceeds the official braking table limit (max 30‰).", slope),
			Warnings:            warnings,
		}, train, nil
	}

	// 4. Query Official Braking Table
	maxSpeed, err := s.ruleRepo.GetMaxSpeed(slope, brakePercentage)
	if err != nil {
		return nil, nil, err
	}

	result := &domain.CalculationResult{
		BrakePercentage:     brakePercentage,
		HandBrakePercentage: handBrakePercentage,
		MaxSpeed:            maxSpeed,
		Warnings:            warnings,
	}

	if maxSpeed > 0 {
		result.IsSafe = true
		result.Message = fmt.Sprintf("Train is safe to depart at up to %d km/h (Brake: %d%%).", maxSpeed, brakePercentage)
	} else {
		result.IsSafe = false
		result.Message = fmt.Sprintf("Insufficient braking (%d%%) for slope %d‰.", brakePercentage, slope)
	}

	return result, train, nil
}
