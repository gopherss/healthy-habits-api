package persistence

import (
	"healthy-habits-api/internal/core/domain"

	"gorm.io/gorm"
)

type habitRepository struct {
	db *gorm.DB
}

func NewHabitRepository(db *gorm.DB) *habitRepository {
	return &habitRepository{db}
}

func (r *habitRepository) FindAll() ([]domain.Habit, error) {
	var habits []domain.Habit
	err := r.db.Find(&habits).Error
	return habits, err
}

func (r *habitRepository) FindByID(id uint) (domain.Habit, error) {
	var habit domain.Habit
	if err := r.db.First(&habit, id).Error; err != nil {
		return habit, err
	}
	return habit, nil
}

func (r *habitRepository) Save(h domain.Habit) error {
	return r.db.Create(&h).Error
}

func (r *habitRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Habit{}, id).Error
}
