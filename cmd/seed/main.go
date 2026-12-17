package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	"github.com/xuri/excelize/v2"
)

const (
	dbPath        = "./internal/adapter/storage/sqlite/seed/railguard_seed.db"
	wagonsFile    = "./assets/data/m.f.wagon-bari.xlsx"
	brakeFile     = "./assets/data/braek_per.xlsx"
	dangerFile    = "./assets/data/dangers.xlsx"
	schemaVersion = 2
)

var persianDigitsReplacer = strings.NewReplacer(
	"۰", "0", "۱", "1", "۲", "2", "۳", "3", "۴", "4",
	"۵", "5", "۶", "6", "۷", "7", "۸", "8", "۹", "9",
	"..", ".", "*", "",
)

func cleanNumberStr(s string) string {
	s = strings.TrimSpace(s)
	return persianDigitsReplacer.Replace(s)
}

func main() {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("Failed to create seed directory: %v", err)
	}
	_ = os.Remove(dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Failed to open DB: %v", err)
	}
	defer db.Close()

	createSchema(db)
	importWagons(db)
	importBrakeRules(db)
	importDangerMatrix(db)

	if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d; VACUUM;", schemaVersion)); err != nil {
		log.Fatalf("Failed to finalize DB: %v", err)
	}

	fmt.Printf("\n✅ Seed database (v%d) built successfully at: %s\n", schemaVersion, dbPath)
}

func createSchema(db *sql.DB) {
	queries := []string{
		`CREATE TABLE wagon_specs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			wagon_type TEXT NOT NULL DEFAULT '',
			axis_count INTEGER NOT NULL DEFAULT 0,
			start_number INTEGER NOT NULL,
			end_number INTEGER NOT NULL,
			start_riv INTEGER NOT NULL DEFAULT 0,
			end_riv INTEGER NOT NULL DEFAULT 0,
			riv_code TEXT NOT NULL DEFAULT '',
			manufacturer TEXT NOT NULL DEFAULT '',
			year TEXT NOT NULL DEFAULT '',
			bearing_type TEXT NOT NULL DEFAULT '',
			bogie_type TEXT NOT NULL DEFAULT '',
			spring_type TEXT NOT NULL DEFAULT '',
			hand_brake_type TEXT NOT NULL DEFAULT '',
			hand_brake_weight REAL NOT NULL DEFAULT 0,
			control_valve TEXT NOT NULL DEFAULT '',
			brake_cylinder TEXT NOT NULL DEFAULT '',
			brake_weight_empty REAL NOT NULL DEFAULT 0,
			brake_weight_loaded REAL NOT NULL DEFAULT 0,
			coupling_type TEXT NOT NULL DEFAULT '',
			load_volume REAL NOT NULL DEFAULT 0,
			max_capacity REAL NOT NULL DEFAULT 0,
			wagon_weight_empty REAL NOT NULL DEFAULT 0,
			wagon_weight_loaded REAL NOT NULL DEFAULT 0,
			wagon_length REAL NOT NULL DEFAULT 0,
			load_length REAL NOT NULL DEFAULT 0,
			load_width REAL NOT NULL DEFAULT 0,
			bogie_pivot_dist REAL NOT NULL DEFAULT 0,
			floor_height REAL NOT NULL DEFAULT 0,
			internal_height REAL NOT NULL DEFAULT 0,
			wheel_diameter REAL NOT NULL DEFAULT 0
		);`,
		`CREATE INDEX idx_wagon_specs_range ON wagon_specs (start_number, end_number);`,
		`CREATE INDEX idx_wagon_specs_riv ON wagon_specs (start_riv, end_riv);`,

		`CREATE TABLE brake_rules (
			slope INTEGER NOT NULL,
			max_speed INTEGER NOT NULL,
			min_brake_percentage INTEGER NOT NULL,
			PRIMARY KEY (slope, max_speed)
		);`,

		`CREATE TABLE danger_rules (
			code_a TEXT NOT NULL,
			code_b TEXT NOT NULL,
			status TEXT NOT NULL,
			PRIMARY KEY (code_a, code_b)
		);`,

		`CREATE TABLE danger_descriptions (
			code TEXT PRIMARY KEY,
			description TEXT NOT NULL DEFAULT ''
		);`,

		`CREATE TABLE train_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			train_number TEXT NOT NULL DEFAULT '',
			driver_name TEXT NOT NULL DEFAULT '',
			created_at DATETIME NOT NULL,
			slope INTEGER NOT NULL DEFAULT 0,
			total_weight REAL NOT NULL DEFAULT 0,
			max_speed INTEGER NOT NULL DEFAULT 0,
			locos_json TEXT NOT NULL DEFAULT '[]',
			wagons_json TEXT NOT NULL DEFAULT '[]'
		);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			log.Fatalf("Schema creation failed: %v\nQuery: %s", err, q)
		}
	}
	fmt.Println("Created database schema.")
}

func importWagons(db *sql.DB) {
	fmt.Println("Importing wagons from Excel...")
	f, err := excelize.OpenFile(wagonsFile)
	if err != nil {
		log.Fatalf("Cannot open wagons file: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		log.Fatalf("Cannot read wagon rows: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT INTO wagon_specs (
		wagon_type, axis_count, start_number, end_number, start_riv, end_riv,
		riv_code, manufacturer, year, bearing_type, bogie_type, spring_type,
		hand_brake_type, hand_brake_weight, control_valve, brake_cylinder,
		brake_weight_empty, brake_weight_loaded, coupling_type,
		load_volume, max_capacity, wagon_weight_empty, wagon_weight_loaded,
		wagon_length, load_length, load_width, bogie_pivot_dist,
		floor_height, internal_height, wheel_diameter
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	inserted := 0
	for i, row := range rows {
		if i == 0 || len(row) < 4 {
			continue
		}

		getStr := func(idx int) string {
			if idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}
		getFloat := func(idx int) float64 {
			raw := cleanNumberStr(getStr(idx))
			if raw == "" || raw == "-" || raw == "---" {
				return 0
			}
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return 0
			}
			return v
		}
		getInt := func(idx int) int {
			raw := cleanNumberStr(getStr(idx))
			if raw == "" {
				return 0
			}
			v, _ := strconv.Atoi(raw)
			return v
		}
		getInt64 := func(idx int) int64 {
			raw := strings.ReplaceAll(cleanNumberStr(getStr(idx)), " ", "")
			raw = strings.ReplaceAll(raw, "-", "")
			if raw == "" {
				return 0
			}
			v, _ := strconv.ParseInt(raw, 10, 64)
			return v
		}

		startNum := getInt(2)
		endNum := getInt(3)
		if startNum == 0 || endNum == 0 {
			continue
		}
		if startNum > endNum {
			startNum, endNum = endNum, startNum
		}

		startRIV := getInt64(4)
		endRIV := getInt64(5)
		// Fix known typo in Row 101 (69 -> 96)
		if startRIV == 8100967836001 && endRIV == 8100697836600 {
			endRIV = 8100967836600
		}
		if startRIV > 0 && endRIV > 0 && startRIV > endRIV {
			startRIV, endRIV = endRIV, startRIV
		}

		maxCap := getFloat(20)
		wEmpty := getFloat(21)
		wLoaded := getFloat(22)
		if maxCap == 0 && wLoaded > 0 && wEmpty > 0 {
			maxCap = wLoaded - wEmpty
		}
		if wLoaded == 0 && maxCap > 0 && wEmpty > 0 {
			wLoaded = wEmpty + maxCap
		}

		length := getFloat(23)
		if length > 100 {
			log.Printf("⚠️ Row %d suspicious length %.2f -> auto-corrected to %.2f", i+1, length, length/100.0)
			length = length / 100.0
		}

		_, err = stmt.Exec(
			getStr(0), getInt(1), startNum, endNum, startRIV, endRIV,
			getStr(6), getStr(7), getStr(8), getStr(9), getStr(10), getStr(11),
			getStr(12), getFloat(13), getStr(14), getStr(15),
			getFloat(16), getFloat(17), getStr(18),
			getFloat(19), maxCap, wEmpty, wLoaded,
			length, getFloat(24), getFloat(25), getFloat(26),
			getFloat(27), getFloat(28), getFloat(29),
		)
		if err != nil {
			log.Fatalf("Error inserting wagon row %d: %v", i+1, err)
		}
		inserted++
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Imported %d wagon series (with RIV ranges).\n", inserted)
}

func importBrakeRules(db *sql.DB) {
	fmt.Println("Importing brake rules...")
	f, err := excelize.OpenFile(brakeFile)
	if err != nil {
		log.Fatalf("Cannot open brake file: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		log.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare("INSERT INTO brake_rules (slope, max_speed, min_brake_percentage) VALUES (?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	var speeds []int
	for c := 1; c < len(rows[0]); c++ {
		spd, err := strconv.Atoi(cleanNumberStr(rows[0][c]))
		if err != nil {
			log.Fatalf("Invalid speed header at col %d: %q", c, rows[0][c])
		}
		speeds = append(speeds, spd)
	}

	inserted := 0
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		if len(row) == 0 {
			continue
		}
		slope, err := strconv.Atoi(cleanNumberStr(row[0]))
		if err != nil {
			continue
		}
		for c := 1; c < len(row) && c-1 < len(speeds); c++ {
			cell := cleanNumberStr(row[c])
			if cell == "" {
				continue
			}
			minBrakePct, err := strconv.Atoi(cell)
			if err != nil {
				continue
			}
			speed := speeds[c-1]
			if slope == 9 && speed == 40 && minBrakePct == 19 {
				minBrakePct = 22
			}
			if _, err := stmt.Exec(slope, speed, minBrakePct); err != nil {
				log.Fatalf("Error inserting brake rule: %v", err)
			}
			inserted++
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Imported %d brake rules.\n", inserted)
}

func importDangerMatrix(db *sql.DB) {
	fmt.Println("Importing dangerous goods matrix...")
	f, err := excelize.OpenFile(dangerFile)
	if err != nil {
		log.Fatalf("Cannot open danger file: %v", err)
	}
	defer f.Close()

	rows, err := f.GetRows("Sheet1")
	if err != nil {
		log.Fatal(err)
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare("INSERT OR REPLACE INTO danger_rules (code_a, code_b, status) VALUES (?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	headers := rows[0]
	inserted := 0
	for r := 1; r < len(rows); r++ {
		row := rows[r]
		if len(row) == 0 {
			continue
		}
		codeA := strings.TrimSpace(row[0])
		if codeA == "" {
			continue
		}
		for c := 1; c < len(row) && c < len(headers); c++ {
			codeB := strings.TrimSpace(headers[c])
			status := strings.TrimSpace(row[c])
			if codeB == "" || status == "" {
				continue
			}
			if _, err := stmt.Exec(codeA, codeB, status); err != nil {
				log.Fatalf("Error inserting danger rule: %v", err)
			}
			inserted++
		}
	}

	if descRows, err := f.GetRows("Sheet2"); err == nil {
		descStmt, err := tx.Prepare("INSERT OR REPLACE INTO danger_descriptions (code, description) VALUES (?, ?)")
		if err != nil {
			log.Fatal(err)
		}
		defer descStmt.Close()
		for r := 1; r < len(descRows); r++ {
			if len(descRows[r]) < 2 {
				continue
			}
			code := strings.TrimSpace(descRows[r][0])
			desc := strings.TrimSpace(descRows[r][1])
			if code != "" {
				_, _ = descStmt.Exec(code, desc)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Imported %d dangerous goods rules.\n", inserted)
}
