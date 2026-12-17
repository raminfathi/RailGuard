package sqlite

import (
	"database/sql"
	"encoding/json"
	"railguard/internal/core/domain"
	"time"
)

type HistoryRepository struct {
	db *sql.DB
}

func NewHistoryRepository(db *sql.DB) *HistoryRepository {
	return &HistoryRepository{db: db}
}

func (r *HistoryRepository) SaveTrainComposition(h domain.HistoryItem) error {
	locosBytes, err := json.Marshal(h.Locos)
	if err != nil {
		return err
	}
	wagonsBytes, err := json.Marshal(h.Wagons)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO train_history
			(train_number, driver_name, created_at, slope, total_weight, max_speed, locos_json, wagons_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = r.db.Exec(
		query,
		h.TrainNumber, h.DriverName, time.Now(),
		h.Slope, h.TotalWeight, h.MaxSpeed,
		string(locosBytes), string(wagonsBytes),
	)
	return err
}

func (r *HistoryRepository) GetAllHistory() ([]domain.HistoryItem, error) {
	rows, err := r.db.Query(`
		SELECT id, train_number, driver_name, created_at, slope, total_weight, max_speed, locos_json, wagons_json
		FROM train_history
		ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []domain.HistoryItem
	for rows.Next() {
		var h domain.HistoryItem
		var locosJSON, wagonsJSON string

		if err := rows.Scan(
			&h.ID, &h.TrainNumber, &h.DriverName, &h.CreatedAt,
			&h.Slope, &h.TotalWeight, &h.MaxSpeed, &locosJSON, &wagonsJSON,
		); err != nil {
			return nil, err
		}

		_ = json.Unmarshal([]byte(locosJSON), &h.Locos)
		_ = json.Unmarshal([]byte(wagonsJSON), &h.Wagons)
		history = append(history, h)
	}
	return history, rows.Err()
}

func (r *HistoryRepository) DeleteHistory(id int) error {
	_, err := r.db.Exec("DELETE FROM train_history WHERE id = ?", id)
	return err
}
