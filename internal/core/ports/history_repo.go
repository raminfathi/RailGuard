package ports

import "railguard/internal/core/domain"

type HistoryRepository interface {
	SaveTrainComposition(item domain.HistoryItem) error
	GetAllHistory() ([]domain.HistoryItem, error)
	DeleteHistory(id int) error
}
