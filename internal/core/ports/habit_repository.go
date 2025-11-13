package ports

import "healthy-habits-api/internal/core/domain"

type HabitRepository interface {
	FindAll() ([]domain.Habit, error)
	FindByID(id uint) (domain.Habit, error)
	Save(h domain.Habit) error
	Delete(id uint) error
}
