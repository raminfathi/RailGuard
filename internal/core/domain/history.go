package domain

import "time"

type HistoryItem struct {
	ID          int
	TrainNumber string
	DriverName  string
	CreatedAt   time.Time
	Slope       int
	TotalWeight float64
	MaxSpeed    int
	Locos       []Locomotive
	Wagons      []SelectedWagon
}

type DangerDescription struct {
	Code        string
	Description string
}
