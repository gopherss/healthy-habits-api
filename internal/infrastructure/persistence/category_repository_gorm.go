package persistence

import (
	"healthy-habits-api/internal/core/domain"

	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *categoryRepository {
	return &categoryRepository{db}
}

func (r *categoryRepository) FindAll() ([]domain.Category, error) {
	var categories []domain.Category
	if err := r.db.Preload("Habits").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *categoryRepository) FindByID(id uint) (domain.Category, error) {
	var category domain.Category
	if err := r.db.Preload("Habits").First(&category, id).Error; err != nil {
		return category, err
	}
	return category, nil
}

func (r *categoryRepository) Save(category domain.Category) error {
	return r.db.Create(&category).Error
}

func (r *categoryRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Category{}, id).Error
}

func (r *categoryRepository) FindByName(name string) (domain.Category, error) {
	var category domain.Category
	err := r.db.Where("name = ?", name).First(&category).Error
	return category, err
}
