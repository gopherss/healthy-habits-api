package ports

import "healthy-habits-api/internal/core/domain"

type CategoryRepository interface {
	FindAll() ([]domain.Category, error)
	FindByID(id uint) (domain.Category, error)
	Save(category domain.Category) error
	Delete(id uint) error
	FindByName(name string) (domain.Category, error)
}
