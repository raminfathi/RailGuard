package main

import (
	"log"
	"path/filepath"
	"railguard/internal/adapter/storage/sqlite"
	"railguard/internal/core/services"
	"railguard/internal/ui"

	"fyne.io/fyne/v2/app"
)

func main() {
	// 1. Single Fyne App instance with Unique ID (required for Android Storage/Preferences)
	myApp := app.NewWithID("com.ramin.railguard")

	// 2. Database Path Logic (Android / Desktop)
	dbPath := "./railguard.db"
	if storageRoot := myApp.Storage().RootURI(); storageRoot != nil && storageRoot.Scheme() == "file" {
		dbPath = filepath.Join(storageRoot.Path(), "railguard.db")
	}

	// 3. Open single shared SQLite DB (auto-bootstraps from embedded seed on first launch)
	db, err := sqlite.OpenDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// 4. Initialize Repositories
	wagonRepo := sqlite.NewWagonRepository(db)
	ruleRepo := sqlite.NewRuleRepository(db)
	historyRepo := sqlite.NewHistoryRepository(db)

	// 5. Initialize Core Services
	brakeCalculator := services.NewBrakeCalculatorService(ruleRepo)
	safetyValidator, err := services.NewSafetyValidatorService(ruleRepo)
	if err != nil {
		log.Fatalf("Failed to initialize Safety Validator: %v", err)
	}

	// 6. Initialize & Run UI (injecting the single FyneApp instance)
	application := ui.NewApp(myApp, wagonRepo, historyRepo, brakeCalculator, safetyValidator)
	application.Run()
}
