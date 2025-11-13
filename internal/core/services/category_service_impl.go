package services

import (
	"errors"
	"healthy-habits-api/internal/core/domain"
	"healthy-habits-api/internal/core/ports"
	"strings"
)

type categoryService struct {
	repo ports.CategoryRepository
}

func NewCategoryService(repo ports.CategoryRepository) *categoryService {
	return &categoryService{repo}
}

func (s *categoryService) GetAll() ([]domain.Category, error) {
	return s.repo.FindAll()
}

func (s *categoryService) GetByID(id uint) (domain.Category, error) {
	return s.repo.FindByID(id)
}

func (s *categoryService) Create(category domain.Category) error {
	if strings.TrimSpace(category.Name) == "" {
		return errors.New("category name is required")
	}

	existing, _ := s.repo.FindByName(category.Name)
	if existing.ID != 0 {
		return errors.New("category name already exists")
	}

	return s.repo.Save(category)
}

func (s *categoryService) Delete(id uint) error {
	return s.repo.Delete(id)
}
