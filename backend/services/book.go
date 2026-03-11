package services

import (
	"bookstore/models"
	"bookstore/repository"
	"errors"
)

type BookService struct {
	bookRepo     *repository.BookRepository
	categoryRepo *repository.CategoryRepository
}

func NewBookService(bookRepo *repository.BookRepository, categoryRepo *repository.CategoryRepository) *BookService {
	return &BookService{
		bookRepo:     bookRepo,
		categoryRepo: categoryRepo,
	}
}

func (s *BookService) ListBooks(page, pageSize int, keyword string, categoryID uint, sortBy string) ([]models.Book, int64, error) {
	return s.bookRepo.List(page, pageSize, keyword, categoryID, sortBy)
}

func (s *BookService) GetBookByID(id uint) (*models.Book, error) {
	return s.bookRepo.GetByID(id)
}

func (s *BookService) CreateBook(book *models.Book, categoryIDs []uint) error {
	if len(categoryIDs) > 0 {
		var categories []models.Category
		for _, catID := range categoryIDs {
			cat, err := s.categoryRepo.GetByID(catID)
			if err == nil {
				categories = append(categories, *cat)
			}
		}
		book.Categories = categories
	}
	return s.bookRepo.Create(book)
}

func (s *BookService) UpdateBook(book *models.Book, categoryIDs []uint) error {
	if len(categoryIDs) > 0 {
		var categories []models.Category
		for _, catID := range categoryIDs {
			cat, err := s.categoryRepo.GetByID(catID)
			if err == nil {
				categories = append(categories, *cat)
			}
		}
		book.Categories = categories
	}
	return s.bookRepo.Update(book)
}

func (s *BookService) DeleteBook(id uint) error {
	return s.bookRepo.Delete(id)
}

// Compatibility methods for handlers using shorter method names.
func (s *BookService) GetByID(id uint) (*models.Book, error) {
	return s.GetBookByID(id)
}

func (s *BookService) Create(book *models.Book, categoryIDs []uint) error {
	return s.CreateBook(book, categoryIDs)
}

func (s *BookService) Update(id uint, book *models.Book, categoryIDs []uint) error {
	book.ID = id
	return s.UpdateBook(book, categoryIDs)
}

func (s *BookService) Delete(id uint) error {
	return s.DeleteBook(id)
}

func (s *BookService) UpdateStock(id uint, quantity int) error {
	book, err := s.bookRepo.GetByID(id)
	if err != nil {
		return err
	}

	if book.Stock+quantity < 0 {
		return errors.New("insufficient stock")
	}

	return s.bookRepo.UpdateStock(id, quantity)
}
