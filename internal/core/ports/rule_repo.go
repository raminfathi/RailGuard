package ports

import "railguard/internal/core/domain"

type RuleRepository interface {
	GetMaxSpeed(slope int, brakePercentage int) (int, error)
	GetAllDangerRules() ([]domain.DangerRule, error)
	GetDangerDescriptions() (map[string]string, error)
}
