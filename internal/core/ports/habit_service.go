package ports

import "healthy-habits-api/internal/core/domain"

type HabitService interface {
	GetAll() ([]domain.Habit, error)
	GetByID(id uint) (domain.Habit, error)
	Create(h domain.Habit) error
	Delete(id uint) error
}
