package repository

import (
	"bookstore/models"

	"gorm.io/gorm"
)

type BookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) *BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *models.Book) error {
	return r.db.Create(book).Error
}

func (r *BookRepository) GetByID(id uint) (*models.Book, error) {
	var book models.Book
	err := r.db.Preload("Categories").First(&book, id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) List(page, pageSize int, keyword string, categoryID uint, sortBy string) ([]models.Book, int64, error) {
	var books []models.Book
	var total int64

	query := r.db.Model(&models.Book{})

	if keyword != "" {
		query = query.Where("title LIKE ? OR author LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	if categoryID > 0 {
		query = query.Joins("JOIN book_categories ON book_categories.book_id = books.id").
			Where("book_categories.category_id = ?", categoryID)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	orderClause := "created_at DESC"
	switch sortBy {
	case "price_asc":
		orderClause = "price ASC"
	case "price_desc":
		orderClause = "price DESC"
	}

	offset := (page - 1) * pageSize
	query = query.Preload("Categories").Offset(offset).Limit(pageSize).Order(orderClause)

	if categoryID > 0 {
		query = query.Joins("JOIN book_categories ON book_categories.book_id = books.id").
			Where("book_categories.category_id = ?", categoryID)
	}

	err = query.Find(&books).Error
	return books, total, err
}

func (r *BookRepository) Update(book *models.Book) error {
	return r.db.Save(book).Error
}

func (r *BookRepository) Delete(id uint) error {
	return r.db.Delete(&models.Book{}, id).Error
}

func (r *BookRepository) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&models.Book{}).Where("id = ?", id).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}
