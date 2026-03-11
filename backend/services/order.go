package services

import (
	"bookstore/models"
	"bookstore/repository"
	"bookstore/utils"
	"errors"
	"time"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	cartRepo    *repository.CartRepository
	addressRepo *repository.AddressRepository
	bookRepo    *repository.BookRepository
	auditRepo   *repository.AuditLogRepository
}

func NewOrderService(orderRepo *repository.OrderRepository, cartRepo *repository.CartRepository,
	addressRepo *repository.AddressRepository, bookRepo *repository.BookRepository,
	auditRepo *repository.AuditLogRepository) *OrderService {
	return &OrderService{
		orderRepo:   orderRepo,
		cartRepo:    cartRepo,
		addressRepo: addressRepo,
		bookRepo:    bookRepo,
		auditRepo:   auditRepo,
	}
}

func (s *OrderService) CreateOrder(userID, addressID uint, remark string, currentUser *models.User) (*models.Order, error) {
	cartItems, err := s.cartRepo.GetByUserID(userID)
	if err != nil || len(cartItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	address, err := s.addressRepo.GetByID(addressID)
	if err != nil {
		return nil, errors.New("address not found")
	}

	if address.UserID != userID {
		return nil, errors.New("invalid address")
	}

	var orderItems []models.OrderItem
	var totalAmount float64

	for _, item := range cartItems {
		if item.Book.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for book: " + item.Book.Title)
		}

		subtotal := float64(item.Quantity) * item.Book.Price
		orderItems = append(orderItems, models.OrderItem{
			BookID:     item.BookID,
			BookTitle:  item.Book.Title,
			BookAuthor: item.Book.Author,
			BookCover:  item.Book.Cover,
			Price:      item.Book.Price,
			Quantity:   item.Quantity,
			Subtotal:   subtotal,
		})
		totalAmount += subtotal
	}

	fullAddress := address.Province + " " + address.City + " " + address.District + " " + address.Detail

	order := &models.Order{
		UserID:       userID,
		OrderNo:      utils.GenerateOrderNo(),
		Status:       models.OrderStatusPending,
		TotalAmount:  totalAmount,
		ReceiverName: address.Name,
		ReceiverPhone: address.Phone,
		Address:      fullAddress,
		Remark:       remark,
		OrderItems:   orderItems,
	}

	if err := s.orderRepo.Create(order); err != nil {
		return nil, err
	}

	for _, item := range cartItems {
		if err := s.bookRepo.UpdateStock(item.BookID, -item.Quantity); err != nil {
			return nil, err
		}
	}

	if err := s.cartRepo.ClearCart(userID); err != nil {
		return nil, err
	}

	if currentUser != nil {
		s.auditRepo.Create(&models.AuditLog{
			UserID:     currentUser.ID,
			Username:   currentUser.Username,
			Action:     models.AuditActionCreate,
			Resource:   "order",
			ResourceID: order.ID,
			Details:    "Created order " + order.OrderNo,
		})
	}

	return order, nil
}

func (s *OrderService) GetOrderByID(id uint, userID uint, isAdmin bool) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !isAdmin && order.UserID != userID {
		return nil, errors.New("access denied")
	}

	return order, nil
}

func (s *OrderService) GetUserOrders(userID uint, page, pageSize int) ([]models.Order, int64, error) {
	return s.orderRepo.GetByUserID(userID, page, pageSize)
}

func (s *OrderService) ListOrders(page, pageSize int, status, keyword string) ([]models.Order, int64, error) {
	return s.orderRepo.List(page, pageSize, status, keyword)
}

func (s *OrderService) PayOrder(id uint, paymentMethod string, userID uint, currentUser *models.User) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if order.UserID != userID {
		return nil, errors.New("access denied")
	}

	if order.Status != models.OrderStatusPending {
		return nil, errors.New("order cannot be paid")
	}

	order.Status = models.OrderStatusPaid
	order.PaymentMethod = paymentMethod
	now := time.Now()
	order.PaymentTime = &now

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	if currentUser != nil {
		s.auditRepo.Create(&models.AuditLog{
			UserID:     currentUser.ID,
			Username:   currentUser.Username,
			Action:     models.AuditActionUpdate,
			Resource:   "order",
			ResourceID: order.ID,
			Details:    "Paid order " + order.OrderNo,
		})
	}

	return order, nil
}

func (s *OrderService) ShipOrder(id uint, currentUser *models.User) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if order.Status != models.OrderStatusPaid {
		return nil, errors.New("order cannot be shipped")
	}

	order.Status = models.OrderStatusShipped
	now := time.Now()
	shipTime := now
	order.ShipmentTime = &shipTime

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	s.auditRepo.Create(&models.AuditLog{
		UserID:     currentUser.ID,
		Username:   currentUser.Username,
		Action:     models.AuditActionUpdate,
		Resource:   "order",
		ResourceID: order.ID,
		Details:    "Shipped order " + order.OrderNo,
	})

	return order, nil
}

func (s *OrderService) CancelOrder(id uint, userID uint, currentUser *models.User, isAdmin bool) (*models.Order, error) {
	order, err := s.orderRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if !isAdmin && order.UserID != userID {
		return nil, errors.New("access denied")
	}

	if order.Status == models.OrderStatusShipped || order.Status == models.OrderStatusCompleted {
		return nil, errors.New("order cannot be cancelled")
	}

	order.Status = models.OrderStatusCancelled

	if err := s.orderRepo.Update(order); err != nil {
		return nil, err
	}

	for _, item := range order.OrderItems {
		s.bookRepo.UpdateStock(item.BookID, item.Quantity)
	}

	s.auditRepo.Create(&models.AuditLog{
		UserID:     currentUser.ID,
		Username:   currentUser.Username,
		Action:     models.AuditActionUpdate,
		Resource:   "order",
		ResourceID: order.ID,
		Details:    "Cancelled order " + order.OrderNo,
	})

	return order, nil
}

// Compatibility methods for handlers using shorter method names.
func (s *OrderService) GetByUserID(userID uint, page, pageSize int) ([]models.Order, int64, error) {
	return s.GetUserOrders(userID, page, pageSize)
}

func (s *OrderService) GetByID(id uint) (*models.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderService) Create(userID, addressID uint) (*models.Order, error) {
	currentUser := &models.User{ID: userID}
	return s.CreateOrder(userID, addressID, "", currentUser)
}

func (s *OrderService) Pay(id uint, userID uint) error {
	currentUser := &models.User{ID: userID}
	_, err := s.PayOrder(id, "", userID, currentUser)
	return err
}
