package services_test

import (
	"railguard/internal/core/domain"
	"railguard/internal/core/services"
	"testing"
)

// --- Mock Rule Repository for Unit Tests ---
type mockRuleRepo struct {
	rules []domain.DangerRule
	speed func(slope, brake int) (int, error)
}

func (m *mockRuleRepo) GetMaxSpeed(slope, brake int) (int, error) {
	if m.speed != nil {
		return m.speed(slope, brake)
	}
	if brake >= 50 {
		return 60, nil
	}
	return 0, nil
}

func (m *mockRuleRepo) GetAllDangerRules() ([]domain.DangerRule, error) {
	return m.rules, nil
}

func (m *mockRuleRepo) GetDangerDescriptions() (map[string]string, error) {
	return map[string]string{"3a": "Gasoline / Crude Oil"}, nil
}

func makeWagon(num int, loaded, brakeOK, dangerous bool, dangerCode string) domain.SelectedWagon {
	w := domain.SelectedWagon{
		WagonSpec: domain.Wagon{
			Number:            num,
			Axles:             4,
			WeightEmpty:       23,
			WeightLoaded:      90,
			BrakeWeightEmpty:  26,
			BrakeWeightLoaded: 53,
			HandBrakeWeight:   24,
			Length:            16.8,
		},
		IsLoaded:           loaded,
		IsMainBrakeHealthy: brakeOK,
		IsHandBrakeHealthy: true,
		HasDangerousGoods:  dangerous,
		DangerousGoodsCode: dangerCode,
	}
	w.RecalculateEffective()
	return w
}

func TestSafetyValidator_CompositionRules(t *testing.T) {
	repo := &mockRuleRepo{
		rules: []domain.DangerRule{
			{CodeA: "1", CodeB: "3a", Status: "-"},
			{CodeA: "2b", CodeB: "2a", Status: "2"},
			{CodeA: "6-2", CodeB: "8", Status: "1"},
			{CodeA: "3a", CodeB: "3bc", Status: "+"},
			{CodeA: "3a", CodeB: "3a", Status: "*"},
			{CodeA: "2b", CodeB: "9", Status: "+"},
			{CodeA: "2a", CodeB: "9", Status: "+"},
		},
	}

	validator, err := services.NewSafetyValidatorService(repo)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	safeWagon := func(num int) domain.SelectedWagon {
		return makeWagon(num, true, true, false, "")
	}

	tests := []struct {
		name     string
		wagons   []domain.SelectedWagon
		wantSafe bool
	}{
		{
			name: "Dangerous wagon at position 1 behind locomotive fails",
			wagons: []domain.SelectedWagon{
				makeWagon(140001, true, true, true, "2b"),
				safeWagon(141001),
				safeWagon(141002),
			},
			wantSafe: false,
		},
		{
			name: "Dangerous wagon at position 2 behind locomotive fails",
			wagons: []domain.SelectedWagon{
				safeWagon(141001),
				makeWagon(140001, true, true, true, "2b"),
				safeWagon(141002),
			},
			wantSafe: false,
		},
		{
			name: "Dangerous wagon at position 3 (after 2 safe buffers) passes",
			wagons: []domain.SelectedWagon{
				safeWagon(141001),
				safeWagon(141002),
				makeWagon(140001, true, true, true, "2b"),
			},
			wantSafe: true,
		},
		{
			name: "Forbidden pair (-) fails even with 4 safe buffers",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "1"),
				safeWagon(100003), safeWagon(100004), safeWagon(100005), safeWagon(100006),
				makeWagon(100007, true, true, true, "3a"),
			},
			wantSafe: false,
		},
		{
			name: "Rule (2) fails with only 1 safe buffer",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "2b"),
				safeWagon(100003),
				makeWagon(100004, true, true, true, "2a"),
			},
			wantSafe: false,
		},
		{
			name: "Rule (2) passes with 2 safe buffers",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "2b"),
				safeWagon(100003),
				safeWagon(100004),
				makeWagon(100005, true, true, true, "2a"),
			},
			wantSafe: true,
		},
		{
			name: "Rule (2) FAILS when one of the 2 middle wagons carries dangerous goods (class 9)",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "2b"),
				safeWagon(100003),
				makeWagon(100004, true, true, true, "9"),
				makeWagon(100005, true, true, true, "2a"),
			},
			wantSafe: false,
		},
		{
			name: "Rule (1) fails when adjacent",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "6-2"),
				makeWagon(100003, true, true, true, "8"),
			},
			wantSafe: false,
		},
		{
			name: "Rule (1) passes with 1 non-dangerous buffer",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "6-2"),
				safeWagon(100003),
				makeWagon(100004, true, true, true, "8"),
			},
			wantSafe: true,
		},
		{
			name: "Rule (+) and (*) allow adjacent wagons",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, "3a"),
				makeWagon(100003, true, true, true, "3a"),
				makeWagon(100004, true, true, true, "3bc"),
			},
			wantSafe: true,
		},
		{
			name: "Dangerous wagon with empty code fails",
			wagons: []domain.SelectedWagon{
				safeWagon(100000), safeWagon(100001),
				makeWagon(100002, true, true, true, ""),
			},
			wantSafe: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotSafe, msg := validator.ValidateComposition(tc.wagons)
			if gotSafe != tc.wantSafe {
				t.Errorf("got safe=%v, want=%v (msg: %s)", gotSafe, tc.wantSafe, msg)
			}
		})
	}
}

func TestBrakeCalculator_Calculations(t *testing.T) {
	repo := &mockRuleRepo{
		speed: func(slope, brake int) (int, error) {
			if slope == 10 && brake >= 60 {
				return 75, nil
			}
			if slope == 10 && brake >= 40 {
				return 55, nil
			}
			return 0, nil
		},
	}
	calc := services.NewBrakeCalculatorService(repo)

	locos := []domain.Locomotive{
		{ID: "GT26", Number: 204, Weight: 120, BrakeWeight: 96, Length: 20.4, Axles: 6, IsHot: true, IsBrakeHealthy: true},
	}
	wagons := []domain.SelectedWagon{
		makeWagon(147001, true, true, false, ""),  // Weight 90, Brake 53, HandBrake 24
		makeWagon(147002, true, false, false, ""), // Weight 90, Brake 0 (broken), HandBrake 24
	}

	// Total Weight = 120 + 90 + 90 = 300
	// Total Brake  = 96 + 53 + 0 = 149 -> floor(149/300 * 100) = 49%
	// Total HandBrake = 24 + 24 = 48 -> floor(48/300 * 100) = 16%
	res, train, err := calc.CalculateTrainParameters(locos, wagons, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if train.TotalWeight != 300 {
		t.Errorf("TotalWeight = %.2f, want 300", train.TotalWeight)
	}
	if train.TotalBrake != 149 {
		t.Errorf("TotalBrake = %.2f, want 149", train.TotalBrake)
	}
	if train.BrokenBrakeCount != 1 {
		t.Errorf("BrokenBrakeCount = %d, want 1", train.BrokenBrakeCount)
	}
	if res.BrakePercentage != 49 {
		t.Errorf("BrakePercentage = %d, want 49", res.BrakePercentage)
	}
	if res.HandBrakePercentage != 16 {
		t.Errorf("HandBrakePercentage = %d, want 16", res.HandBrakePercentage)
	}
	if res.MaxSpeed != 55 || !res.IsSafe {
		t.Errorf("MaxSpeed = %d (safe=%v), want 55 (safe=true)", res.MaxSpeed, res.IsSafe)
	}
}
