package repository

import (
	"bookstore/models"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(order *models.Order) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for i := range order.OrderItems {
			// Ensure ID is zero to let database auto-generate
			order.OrderItems[i].ID = 0
			// Set OrderID explicitly
			order.OrderItems[i].OrderID = order.ID
			if err := tx.Create(&order.OrderItems[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *OrderRepository) GetByID(id uint) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("OrderItems").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, email, role")
		}).
		First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetByOrderNo(orderNo string) (*models.Order, error) {
	var order models.Order
	err := r.db.Preload("OrderItems").Where("order_no = ?", orderNo).First(&order).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) GetByUserID(userID uint, page, pageSize int) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{}).Where("user_id = ?", userID)
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = r.db.Where("user_id = ?", userID).
		Preload("OrderItems").
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepository) List(page, pageSize int, status string, keyword string) ([]models.Order, int64, error) {
	var orders []models.Order
	var total int64

	query := r.db.Model(&models.Order{})

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if keyword != "" {
		query = query.Where("order_no LIKE ? OR receiver_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = r.db.Preload("OrderItems").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, email, role")
		}).
		Offset(offset).
		Limit(pageSize).
		Order("created_at DESC").
		Find(&orders).Error
	return orders, total, err
}

func (r *OrderRepository) UpdateStatus(id uint, status models.OrderStatus) error {
	return r.db.Model(&models.Order{}).Where("id = ?", id).
		Update("status", status).Error
}

func (r *OrderRepository) Update(order *models.Order) error {
	return r.db.Save(order).Error
}
