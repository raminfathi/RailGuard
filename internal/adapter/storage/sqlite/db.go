package sqlite

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed seed/railguard_seed.db
var embeddedSeedDB []byte

const currentSchemaVersion = 2

type rawHistoryRow struct {
	trainNumber string
	driverName  string
	createdAt   time.Time
	slope       int
	totalWeight float64
	maxSpeed    int
	locosJSON   string
	wagonsJSON  string
}

// OpenDB opens the SQLite database, automatically bootstrapping or upgrading
// older schemas from the embedded seed while preserving saved train_history.
func OpenDB(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	needSeed := false
	var savedHistory []rawHistoryRow

	info, err := os.Stat(dbPath)
	if os.IsNotExist(err) || (err == nil && info.Size() == 0) {
		needSeed = true
	} else if err == nil {
		// Check schema version of existing DB
		oldDB, openErr := sql.Open("sqlite3", dbPath)
		if openErr != nil {
			needSeed = true
		} else {
			var version int
			if scanErr := oldDB.QueryRow("PRAGMA user_version").Scan(&version); scanErr != nil || version < currentSchemaVersion {
				needSeed = true
				// Preserve existing train_history before upgrading
				rows, qErr := oldDB.Query("SELECT train_number, driver_name, created_at, slope, total_weight, max_speed, locos_json, wagons_json FROM train_history")
				if qErr == nil {
					for rows.Next() {
						var r rawHistoryRow
						if rows.Scan(&r.trainNumber, &r.driverName, &r.createdAt, &r.slope, &r.totalWeight, &r.maxSpeed, &r.locosJSON, &r.wagonsJSON) == nil {
							savedHistory = append(savedHistory, r)
						}
					}
					rows.Close()
				}
			}
			oldDB.Close()
		}
	}

	if needSeed {
		_ = os.Remove(dbPath + "-wal")
		_ = os.Remove(dbPath + "-shm")
		if err := os.WriteFile(dbPath, embeddedSeedDB, 0o644); err != nil {
			return nil, fmt.Errorf("write seed db: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000", dbPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Restore preserved history after upgrade
	if len(savedHistory) > 0 {
		stmt, err := db.Prepare(`INSERT INTO train_history (train_number, driver_name, created_at, slope, total_weight, max_speed, locos_json, wagons_json) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
		if err == nil {
			for _, r := range savedHistory {
				_, _ = stmt.Exec(r.trainNumber, r.driverName, r.createdAt, r.slope, r.totalWeight, r.maxSpeed, r.locosJSON, r.wagonsJSON)
			}
			stmt.Close()
		}
	}

	return db, nil
}
