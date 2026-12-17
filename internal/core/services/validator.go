package services

import (
	"fmt"
	"railguard/internal/core/domain"
	"railguard/internal/core/ports"
	"strings"
)

type SafetyValidatorService struct {
	rulesMap     map[string]map[string]string
	descriptions map[string]string
}

func NewSafetyValidatorService(repo ports.RuleRepository) (*SafetyValidatorService, error) {
	rulesList, err := repo.GetAllDangerRules()
	if err != nil {
		return nil, err
	}

	rulesMap := make(map[string]map[string]string)
	for _, r := range rulesList {
		if rulesMap[r.CodeA] == nil {
			rulesMap[r.CodeA] = make(map[string]string)
		}
		rulesMap[r.CodeA][r.CodeB] = r.Status
	}

	descs, err := repo.GetDangerDescriptions()
	if err != nil {
		descs = make(map[string]string)
	}

	return &SafetyValidatorService{
		rulesMap:     rulesMap,
		descriptions: descs,
	}, nil
}

// GetDangerDescriptions returns human-readable cargo examples for danger codes.
func (v *SafetyValidatorService) GetDangerDescriptions() map[string]string {
	return v.descriptions
}

// ValidateCompositionDetailed checks the entire train composition and returns all violations.
func (v *SafetyValidatorService) ValidateCompositionDetailed(wagons []domain.SelectedWagon) domain.ValidationResult {
	res := domain.ValidationResult{
		IsSafe:             true,
		ConflictingIndices: make(map[int]bool),
		Summary:            "All dangerous goods checks passed.",
	}

	addConflict := func(idxA, idxB int, msg string) {
		res.IsSafe = false
		res.Conflicts = append(res.Conflicts, domain.SafetyConflict{
			IndexA:  idxA,
			IndexB:  idxB,
			Message: msg,
		})
		if idxA >= 0 {
			res.ConflictingIndices[idxA] = true
		}
		if idxB >= 0 {
			res.ConflictingIndices[idxB] = true
		}
	}

	// 1. Validate that all dangerous wagons have a hazard code
	//    and are NOT placed in position 1 or 2 behind the locomotive.
	for i, w := range wagons {
		if !w.HasDangerousGoods {
			continue
		}
		if strings.TrimSpace(w.DangerousGoodsCode) == "" {
			addConflict(i, -1, fmt.Sprintf("Wagon #%d (pos %d) is marked dangerous but has no hazard code.", w.WagonSpec.Number, i+1))
			continue
		}
		if i < 2 {
			addConflict(i, -1, fmt.Sprintf(
				"LOCO BUFFER: Wagon #%d (%s, pos %d) cannot be placed in position 1 or 2 behind the locomotive (2 non-dangerous buffer wagons required).",
				w.WagonSpec.Number, strings.TrimSpace(w.DangerousGoodsCode), i+1,
			))
		}
	}

	// 2. Check all pairs of dangerous wagons against the compatibility matrix
	for i := 0; i < len(wagons); i++ {
		if !wagons[i].HasDangerousGoods || strings.TrimSpace(wagons[i].DangerousGoodsCode) == "" {
			continue
		}

		for j := i + 1; j < len(wagons); j++ {
			if !wagons[j].HasDangerousGoods || strings.TrimSpace(wagons[j].DangerousGoodsCode) == "" {
				continue
			}

			codeA := strings.TrimSpace(wagons[i].DangerousGoodsCode)
			codeB := strings.TrimSpace(wagons[j].DangerousGoodsCode)
			status := v.getRuleStatus(codeA, codeB)

			// Count ONLY non-dangerous buffer wagons strictly between i and j
			nonDangerousBuffers := 0
			for k := i + 1; k < j; k++ {
				if !wagons[k].HasDangerousGoods {
					nonDangerousBuffers++
				}
			}

			switch status {
			case "-":
				// Forbidden to be carried together in the same train
				addConflict(i, j, fmt.Sprintf(
					"FORBIDDEN: Wagon #%d (%s, pos %d) and Wagon #%d (%s, pos %d) cannot be transported in the same train.",
					wagons[i].WagonSpec.Number, codeA, i+1,
					wagons[j].WagonSpec.Number, codeB, j+1,
				))

			case "1":
				// Requires at least 1 non-dangerous buffer wagon
				if nonDangerousBuffers < 1 {
					addConflict(i, j, fmt.Sprintf(
						"SEPARATION (1): Wagon #%d (%s, pos %d) and Wagon #%d (%s, pos %d) need at least 1 non-dangerous buffer wagon (found %d).",
						wagons[i].WagonSpec.Number, codeA, i+1,
						wagons[j].WagonSpec.Number, codeB, j+1,
						nonDangerousBuffers,
					))
				}

			case "2":
				// Requires at least 2 non-dangerous buffer wagons
				if nonDangerousBuffers < 2 {
					addConflict(i, j, fmt.Sprintf(
						"SEPARATION (2): Wagon #%d (%s, pos %d) and Wagon #%d (%s, pos %d) need at least 2 non-dangerous buffer wagons (found %d).",
						wagons[i].WagonSpec.Number, codeA, i+1,
						wagons[j].WagonSpec.Number, codeB, j+1,
						nonDangerousBuffers,
					))
				}

			case "*", "+":
				// Permitted
				continue

			default:
				// Unknown rule -> fail-safe reject
				addConflict(i, j, fmt.Sprintf(
					"UNKNOWN RULE (%q): Wagon #%d (%s) and Wagon #%d (%s) rejected for safety.",
					status, wagons[i].WagonSpec.Number, codeA, wagons[j].WagonSpec.Number, codeB,
				))
			}
		}
	}

	if !res.IsSafe {
		msgs := make([]string, 0, len(res.Conflicts))
		for _, c := range res.Conflicts {
			msgs = append(msgs, "• "+c.Message)
		}
		res.Summary = strings.Join(msgs, "\n")
	}

	return res
}

// ValidateComposition provides a simple boolean + summary wrapper.
func (v *SafetyValidatorService) ValidateComposition(wagons []domain.SelectedWagon) (bool, string) {
	res := v.ValidateCompositionDetailed(wagons)
	return res.IsSafe, res.Summary
}

func (v *SafetyValidatorService) getRuleStatus(a, b string) string {
	if inner, ok := v.rulesMap[a]; ok {
		if status, ok := inner[b]; ok {
			return status
		}
	}
	if inner, ok := v.rulesMap[b]; ok {
		if status, ok := inner[a]; ok {
			return status
		}
	}
	// Fail-safe: unknown pairs are treated as forbidden
	return "-"
}
