package services

import (
	"errors"
	"healthy-habits-api/internal/core/domain"
	"healthy-habits-api/internal/core/ports"
	"strings"
)

type habitService struct {
	repo ports.HabitRepository
}

func NewHabitService(repo ports.HabitRepository) *habitService {
	return &habitService{repo}
}

func (s *habitService) GetAll() ([]domain.Habit, error) {
	return s.repo.FindAll()
}

func (s *habitService) GetByID(id uint) (domain.Habit, error) {
	return s.repo.FindByID(id)
}

func (s *habitService) Create(h domain.Habit) error {
	if strings.TrimSpace(h.Name) == "" {
		return errors.New("habit name required")
	}
	return s.repo.Save(h)
}

func (s *habitService) Delete(id uint) error {
	return s.repo.Delete(id)
}
