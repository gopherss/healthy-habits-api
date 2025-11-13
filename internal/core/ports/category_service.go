package ports

import "healthy-habits-api/internal/core/domain"

type CategoryService interface {
	GetAll() ([]domain.Category, error)
	GetByID(id uint) (domain.Category, error)
	Create(category domain.Category) error
	Delete(id uint) error
}
