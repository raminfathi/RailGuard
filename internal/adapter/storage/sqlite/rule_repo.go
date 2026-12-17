package sqlite

import (
	"database/sql"
	"fmt"
	"railguard/internal/core/domain"
)

type SQLiteRuleRepo struct {
	db *sql.DB
}

func NewRuleRepository(db *sql.DB) *SQLiteRuleRepo {
	return &SQLiteRuleRepo{db: db}
}

// GetMaxSpeed queries the official braking table for the highest safe speed
// whose required braking percentage does not exceed the train's brakePercent.
func (r *SQLiteRuleRepo) GetMaxSpeed(slope, brakePercent int) (int, error) {
	if slope < 0 {
		return 0, fmt.Errorf("invalid negative slope: %d", slope)
	}
	if slope > 30 || brakePercent <= 0 {
		return 0, nil
	}

	var maxSpeed int
	query := `
		SELECT COALESCE(MAX(max_speed), 0)
		FROM brake_rules
		WHERE slope = ? AND min_brake_percentage <= ?`

	if err := r.db.QueryRow(query, slope, brakePercent).Scan(&maxSpeed); err != nil {
		return 0, err
	}
	return maxSpeed, nil
}

// GetAllDangerRules fetches the complete dangerous goods compatibility matrix.
func (r *SQLiteRuleRepo) GetAllDangerRules() ([]domain.DangerRule, error) {
	rows, err := r.db.Query("SELECT code_a, code_b, status FROM danger_rules")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []domain.DangerRule
	for rows.Next() {
		var rule domain.DangerRule
		if err := rows.Scan(&rule.CodeA, &rule.CodeB, &rule.Status); err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

// GetDangerDescriptions returns cargo examples for dangerous goods codes (from Sheet2).
func (r *SQLiteRuleRepo) GetDangerDescriptions() (map[string]string, error) {
	rows, err := r.db.Query("SELECT code, description FROM danger_descriptions")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	descs := make(map[string]string)
	for rows.Next() {
		var code, desc string
		if err := rows.Scan(&code, &desc); err != nil {
			return nil, err
		}
		descs[code] = desc
	}
	return descs, rows.Err()
}
