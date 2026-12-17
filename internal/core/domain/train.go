package domain

// Train represents the assembled train consisting of locomotives and wagons.
type Train struct {
	Locomotives      []Locomotive    `json:"locomotives"`
	Wagons           []SelectedWagon `json:"wagons"`
	TotalWeight      float64         `json:"total_weight"`
	TotalBrake       float64         `json:"total_brake"`
	TotalHandBrake   float64         `json:"total_hand_brake"`
	TotalLength      float64         `json:"total_length"`
	AxleCount        int             `json:"axle_count"`
	BrokenBrakeCount int             `json:"broken_brake_count"`
}

// CalculationResult holds the final output of the brake calculation.
type CalculationResult struct {
	BrakePercentage     int      `json:"brake_percentage"`
	HandBrakePercentage int      `json:"hand_brake_percentage"`
	MaxSpeed            int      `json:"max_speed"`
	IsSafe              bool     `json:"is_safe"`
	Message             string   `json:"message"`
	Warnings            []string `json:"warnings,omitempty"`
}

type DangerRule struct {
	CodeA  string `json:"code_a"`
	CodeB  string `json:"code_b"`
	Status string `json:"status"` // "*", "+", "-", "1", "2"
}

// SafetyConflict describes a single dangerous goods separation violation.
type SafetyConflict struct {
	IndexA  int
	IndexB  int
	Message string
}

// ValidationResult aggregates all dangerous goods conflicts in the train.
type ValidationResult struct {
	IsSafe             bool
	Conflicts          []SafetyConflict
	ConflictingIndices map[int]bool
	Summary            string
}
