```markdown
# 🚆 RailGuard Pro

![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go)
![Fyne](https://img.shields.io/badge/UI-Fyne%20v2-0EA5E9?style=for-the-badge)
![SQLite](https://img.shields.io/badge/Database-SQLite%20(Embedded)-003B57?style=for-the-badge&logo=sqlite)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20Android-10B981?style=for-the-badge)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

**RailGuard Pro** is a cross-platform railway dispatch and safety verification application built with **Go** and **Fyne v2**. Designed for railway operators, wagon examiners, and dispatchers, it provides offline train composition modeling, official braking-table calculations, dangerous goods compatibility validation, and printable PDF Brake License generation.

---

## 📸 Interface Preview

### Desktop Dispatch Console
![RailGuard Pro Desktop Console](screenshots/desktop.png)

---

## ✨ Key Features

* **🔎 Dual Wagon & RIV Registry Lookup (126 Fleet Series):**
  * Instant offline lookup by **6/7-digit Wagon Number** (including 7-digit refrigerator wagons) or **12/13-digit RIV Number**.
  * Real-time wagon class & axle decoding plus full 28-field technical specification sheets (bogie, triple valve, coupling, wheel diameter, weights, and braking data).
* **📊 Real-Time Telemetry & Official Braking Table (0‰–30‰):**
  * Live KPI dashboard showing **Total Weight**, **Train Length**, **Axle Count**, **Air Brake %**, **Hand Brake %**, and **Maximum Safe Speed**.
  * Uses the official railway slope-vs-braking percentage lookup table (392 verified speed rules across 0–30‰ gradients) with fail-safe floor rounding.
  * Supports isolated/broken wagon brakes, empty/loaded toggling, and preset Iranian Railways locomotives (`GT26`, `AD43C`, `G22/G12`, `GE C30-7i`, `Siemens ER24`).
* **☣️ Dangerous Goods Compatibility Engine (17×17 Matrix):**
  * Enforces the full 17-class dangerous goods separation matrix (`-` Forbidden in same train, `1` / `2` Non-dangerous buffer wagons required, `+` / `*` Permitted).
  * Enforces the **2 non-dangerous protective buffer wagons** rule directly behind locomotives.
  * Visually highlights conflicting wagons (`🚨`) on the train diagram and blocks PDF Brake License issuance until conflicts are resolved.
* **💾 Offline Embedded SQLite + Automatic Migration:**
  * Ships with an embedded SQLite seed database (`//go:embed`) with zero external setup required on Desktop or Android.
  * Automatically upgrades older schema versions via `PRAGMA user_version` while preserving saved train history.
* **📄 Official PDF Brake License Export:**
  * Generates a structured A4 Brake License containing trip metadata, technical KPIs, full wagon consist table, braking compliance status, and signature blocks using cross-platform file-save dialogs.

---

## 🏗️ Architecture

RailGuard Pro follows **Clean / Hexagonal Architecture**:

```text
RailGuard/
├── cmd/
│   ├── app/                      # Main Fyne GUI entry point (Desktop & Android)
│   └── seed/                     # Excel-to-SQLite data sanitizer & seed builder
├── internal/
│   ├── core/
│   │   ├── domain/               # Train, Wagon, Locomotive, History & Safety models
│   │   ├── ports/                # Repository interfaces (Wagon, Rule, History)
│   │   └── services/             # BrakeCalculator & SafetyValidator + Unit Tests
│   ├── adapter/
│   │   ├── storage/sqlite/       # Embedded DB bootstrapper, Range Queries & Integration Tests
│   │   └── report/               # Cross-platform PDF Brake License generator
│   └── ui/                       # Modern dark dispatch console & custom Fyne theme
├── assets/data/                  # Source Excel tables (Wagons, Braking Table, Danger Matrix)
└── .github/workflows/ci.yml      # Automated Go Vet, Tests & Build CI
```

---

## 🚀 Getting Started

### Prerequisites
* **Go 1.22+**
* **C Compiler (GCC / MinGW-w64)** for CGO (`mattn/go-sqlite3` & Fyne OpenGL bindings)

### Run on Desktop
```bash
git clone https://github.com/raminfathi/RailGuard.git
cd RailGuard
go run ./cmd/app
```

### Run Automated Tests
```bash
go test -v ./...
```

### Rebuild Embedded Database from Excel (Optional)
If you update any Excel file inside `assets/data/`, regenerate the embedded seed database:
```bash
go run ./cmd/seed
```

### Build Android APK (via `fyne-cross`)
```bash
fyne-cross android -arch=arm64 -app-id=com.ramin.railguard ./cmd/app
```

---

## ⚠️ Safety Disclaimer

RailGuard Pro is an engineering and operational assistance tool. All train compositions, braking calculations, and dangerous goods clearances must be verified against official national railway regulations and authorized railway personnel before dispatch.

---

## 📄 License

Distributed under the **MIT License**. See [LICENSE](LICENSE) for more information.
```