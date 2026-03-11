package services

import (
	"bookstore/models"
	"bookstore/repository"
	"errors"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		categoryRepo: categoryRepo,
	}
}

func (s *CategoryService) ListCategories() ([]models.Category, error) {
	return s.categoryRepo.List()
}

func (s *CategoryService) ListAllCategories() ([]models.Category, error) {
	return s.categoryRepo.ListAll()
}

func (s *CategoryService) GetCategoryByID(id uint) (*models.Category, error) {
	return s.categoryRepo.GetByID(id)
}

func (s *CategoryService) GetCategoryBySlug(slug string) (*models.Category, error) {
	return s.categoryRepo.GetBySlug(slug)
}

func (s *CategoryService) CreateCategory(category *models.Category) error {
	if _, err := s.categoryRepo.GetBySlug(category.Slug); err == nil {
		return errors.New("category slug already exists")
	}
	return s.categoryRepo.Create(category)
}

func (s *CategoryService) UpdateCategory(category *models.Category) error {
	return s.categoryRepo.Update(category)
}

func (s *CategoryService) DeleteCategory(id uint) error {
	return s.categoryRepo.Delete(id)
}

// Compatibility methods for handlers using shorter method names.
func (s *CategoryService) GetAll() ([]models.Category, error) {
	return s.ListCategories()
}

func (s *CategoryService) GetByID(id uint) (*models.Category, error) {
	return s.GetCategoryByID(id)
}

func (s *CategoryService) Create(category *models.Category) error {
	return s.CreateCategory(category)
}

func (s *CategoryService) Update(id uint, category *models.Category) error {
	category.ID = id
	return s.UpdateCategory(category)
}

func (s *CategoryService) Delete(id uint) error {
	return s.DeleteCategory(id)
}
