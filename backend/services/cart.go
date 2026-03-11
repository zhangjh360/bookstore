package services

import (
	"bookstore/models"
	"bookstore/repository"
	"errors"
)

type CartService struct {
	cartRepo  *repository.CartRepository
	bookRepo  *repository.BookRepository
}

func NewCartService(cartRepo *repository.CartRepository, bookRepo *repository.BookRepository) *CartService {
	return &CartService{
		cartRepo: cartRepo,
		bookRepo: bookRepo,
	}
}

func (s *CartService) GetCart(userID uint) ([]models.CartItem, error) {
	return s.cartRepo.GetByUserID(userID)
}

func (s *CartService) AddItem(userID, bookID, quantity int) error {
	book, err := s.bookRepo.GetByID(uint(bookID))
	if err != nil {
		return errors.New("book not found")
	}

	if book.Stock < quantity {
		return errors.New("insufficient stock")
	}

	item := &models.CartItem{
		UserID:   uint(userID),
		BookID:   uint(bookID),
		Quantity: quantity,
	}

	return s.cartRepo.AddItem(item)
}

func (s *CartService) GetByUserID(userID uint) ([]models.CartItem, error) {
	return s.GetCart(userID)
}

func (s *CartService) Add(item *models.CartItem) error {
	book, err := s.bookRepo.GetByID(item.BookID)
	if err != nil {
		return errors.New("book not found")
	}

	if book.Stock < item.Quantity {
		return errors.New("insufficient stock")
	}

	return s.cartRepo.AddItem(item)
}

func (s *CartService) UpdateQuantity(userID, itemID uint, quantity int) error {
	item, err := s.cartRepo.GetItem(userID, itemID)
	if err != nil {
		return errors.New("cart item not found")
	}

	if item.Book.Stock < quantity {
		return errors.New("insufficient stock")
	}

	return s.cartRepo.UpdateQuantity(userID, item.BookID, quantity)
}

func (s *CartService) Update(itemID, userID uint, quantity int) error {
	return s.UpdateQuantity(userID, itemID, quantity)
}

func (s *CartService) RemoveItem(userID, itemID uint) error {
	return s.cartRepo.RemoveItem(userID, itemID)
}

func (s *CartService) Remove(itemID, userID uint) error {
	return s.RemoveItem(userID, itemID)
}

func (s *CartService) ClearCart(userID uint) error {
	return s.cartRepo.ClearCart(userID)
}
