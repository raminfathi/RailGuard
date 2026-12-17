package sqlite

import (
	"database/sql"
	"fmt"
	"railguard/internal/core/domain"
)

type WagonRepository struct {
	db *sql.DB
}

func NewWagonRepository(db *sql.DB) *WagonRepository {
	return &WagonRepository{db: db}
}

const wagonSelectCols = `
	id, wagon_type, axis_count, start_number, end_number, start_riv, end_riv,
	wagon_weight_empty, wagon_weight_loaded, max_capacity, load_volume,
	brake_weight_empty, brake_weight_loaded,
	wagon_length, load_length, load_width, floor_height, internal_height,
	bogie_pivot_dist, wheel_diameter,
	riv_code, manufacturer, year, bogie_type, bearing_type, spring_type,
	hand_brake_type, hand_brake_weight, control_valve, brake_cylinder, coupling_type`

func scanWagonRow(row *sql.Row) (*domain.Wagon, int, int, int64, int64, error) {
	var w domain.Wagon
	var startNum, endNum int
	var startRIV, endRIV int64

	err := row.Scan(
		&w.ID, &w.Type, &w.Axles, &startNum, &endNum, &startRIV, &endRIV,
		&w.WeightEmpty, &w.WeightLoaded, &w.MaxCapacity, &w.LoadVolume,
		&w.BrakeWeightEmpty, &w.BrakeWeightLoaded,
		&w.Length, &w.LoadLength, &w.LoadWidth, &w.FloorHeight, &w.InternalHeight,
		&w.BogiePivotDistance, &w.WheelDiameter,
		&w.RIVCode, &w.Manufacturer, &w.Year, &w.BogieType, &w.BearingType, &w.SpringType,
		&w.HandBrakeType, &w.HandBrakeWeight, &w.ControlValveType, &w.BrakeCylinderType, &w.CouplingType,
	)
	if err != nil {
		return nil, 0, 0, 0, 0, err
	}
	return &w, startNum, endNum, startRIV, endRIV, nil
}

// GetWagonByNumber finds wagon technical specifications using 6/7-digit wagon number.
func (r *WagonRepository) GetWagonByNumber(number int) (*domain.Wagon, error) {
	query := "SELECT " + wagonSelectCols + " FROM wagon_specs WHERE ? BETWEEN start_number AND end_number LIMIT 1"
	w, startNum, _, startRIV, endRIV, err := scanWagonRow(r.db.QueryRow(query, number))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("wagon #%d not found in fleet registry", number)
		}
		return nil, err
	}

	w.Number = number
	if startRIV > 0 {
		computedRIV := startRIV + int64(number-startNum)
		if endRIV == 0 || computedRIV <= endRIV {
			w.RIVNumber = computedRIV
		}
	}
	return w, nil
}

// GetWagonByRIV finds wagon technical specifications using 12/13-digit RIV number.
func (r *WagonRepository) GetWagonByRIV(riv int64) (*domain.Wagon, error) {
	query := "SELECT " + wagonSelectCols + " FROM wagon_specs WHERE start_riv > 0 AND ? BETWEEN start_riv AND end_riv LIMIT 1"
	w, startNum, endNum, startRIV, _, err := scanWagonRow(r.db.QueryRow(query, riv))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("RIV #%d not found in fleet registry", riv)
		}
		return nil, err
	}

	w.RIVNumber = riv
	computedNum := startNum + int(riv-startRIV)
	if computedNum > endNum {
		computedNum = startNum
	}
	w.Number = computedNum
	return w, nil
}
