package sqlite_test

import (
	"path/filepath"
	"railguard/internal/adapter/storage/sqlite"
	"testing"
)

func TestEmbeddedDatabase_WagonsAndRules(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test_railguard.db")
	db, err := sqlite.OpenDB(dbPath)
	if err != nil {
		t.Fatalf("OpenDB failed: %v", err)
	}
	defer db.Close()

	wagonRepo := sqlite.NewWagonRepository(db)
	ruleRepo := sqlite.NewRuleRepository(db)

	// 1. Verify 6-digit wagon lookup + fixed length typo (Row 48: 353401-353450 -> 13.92m)
	w, err := wagonRepo.GetWagonByNumber(353425)
	if err != nil {
		t.Fatalf("wagon 353425 lookup failed: %v", err)
	}
	if w.Length < 13.9 || w.Length > 14.0 {
		t.Errorf("wagon 353425 length = %.2f, want ~13.92", w.Length)
	}

	// 2. Verify 7-digit refrigerator wagon lookup (8773001-8773025)
	fridge, err := wagonRepo.GetWagonByNumber(8773010)
	if err != nil {
		t.Fatalf("7-digit fridge wagon lookup failed: %v", err)
	}
	if fridge.WeightLoaded != 77 {
		t.Errorf("fridge WeightLoaded = %.1f, want 77", fridge.WeightLoaded)
	}
	// 2b. Verify 13-digit RIV number lookup (2300962910050 -> wagon #140050)
	byRIV, err := wagonRepo.GetWagonByRIV(2300962910050)
	if err != nil {
		t.Fatalf("RIV 2300962910050 lookup failed: %v", err)
	}
	if byRIV.Number != 140050 || byRIV.Axles != 3 {
		t.Errorf("RIV lookup got wagon #%d (%d axles), want #140050 (3 axles)", byRIV.Number, byRIV.Axles)
	}
	// 3. Verify official braking table queries
	speedTests := []struct {
		slope int
		brake int
		want  int
	}{
		{slope: 0, brake: 35, want: 60},   // 60 km/h requires 34%, 65 requires 41%
		{slope: 0, brake: 96, want: 90},   // 90 km/h requires 96%
		{slope: 9, brake: 22, want: 40},   // Fixed typo (was 19 -> 22)
		{slope: 10, brake: 11, want: 0},   // Min required at slope 10 for 20 km/h is 12%
		{slope: 25, brake: 105, want: 70}, // Max listed speed at slope 25 is 70 km/h (101%)
		{slope: 35, brake: 100, want: 0},  // Above table max slope (30)
	}
	for _, tc := range speedTests {
		got, err := ruleRepo.GetMaxSpeed(tc.slope, tc.brake)
		if err != nil {
			t.Fatalf("GetMaxSpeed(%d, %d) error: %v", tc.slope, tc.brake, err)
		}
		if got != tc.want {
			t.Errorf("GetMaxSpeed(slope=%d, brake=%d) = %d, want %d", tc.slope, tc.brake, got, tc.want)
		}
	}

	// 4. Verify complete 17x17 dangerous goods matrix
	rules, err := ruleRepo.GetAllDangerRules()
	if err != nil {
		t.Fatalf("GetAllDangerRules failed: %v", err)
	}
	if len(rules) != 289 {
		t.Errorf("danger rules count = %d, want 289 (17x17)", len(rules))
	}
}
