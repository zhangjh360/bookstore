package repository

import (
	"bookstore/models"

	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) AddItem(item *models.CartItem) error {
	var existing models.CartItem
	err := r.db.Where("user_id = ? AND book_id = ?", item.UserID, item.BookID).
		First(&existing).Error

	if err == gorm.ErrRecordNotFound {
		return r.db.Create(item).Error
	}

	existing.Quantity += item.Quantity
	return r.db.Save(&existing).Error
}

func (r *CartRepository) GetByUserID(userID uint) ([]models.CartItem, error) {
	var items []models.CartItem
	err := r.db.Where("user_id = ?", userID).
		Preload("Book").
		Preload("Book.Categories").
		Find(&items).Error
	return items, err
}

func (r *CartRepository) GetItem(userID, bookID uint) (*models.CartItem, error) {
	var item models.CartItem
	err := r.db.Where("user_id = ? AND book_id = ?", userID, bookID).
		Preload("Book").
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CartRepository) UpdateQuantity(userID, bookID uint, quantity int) error {
	return r.db.Model(&models.CartItem{}).
		Where("user_id = ? AND book_id = ?", userID, bookID).
		Update("quantity", quantity).Error
}

func (r *CartRepository) RemoveItem(userID, itemID uint) error {
	return r.db.Where("user_id = ? AND id = ?", userID, itemID).
		Delete(&models.CartItem{}).Error
}

func (r *CartRepository) ClearCart(userID uint) error {
	return r.db.Where("user_id = ?", userID).
		Delete(&models.CartItem{}).Error
}
