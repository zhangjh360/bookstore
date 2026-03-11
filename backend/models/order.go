package models

import (
	"time"

	"gorm.io/gorm"
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusCompleted OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	UserID        uint           `gorm:"not null" json:"user_id"`
	OrderNo       string         `gorm:"uniqueIndex;not null" json:"order_no"`
	Status        OrderStatus    `gorm:"not null;default:'pending'" json:"status"`
	TotalAmount   float64        `gorm:"not null" json:"total_amount"`
	PaymentMethod string         `json:"payment_method"`
	PaymentTime   *time.Time     `json:"payment_time"`
	ShipmentTime  *time.Time     `json:"shipment_time"`

	ReceiverName  string `gorm:"not null" json:"receiver_name"`
	ReceiverPhone string `gorm:"not null" json:"receiver_phone"`
	Address       string `gorm:"type:text;not null" json:"address"`

	Remark    string         `gorm:"type:text" json:"remark"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	User        User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	OrderItems  []OrderItem `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderItem struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	OrderID     uint      `gorm:"not null" json:"order_id"`
	BookID      uint      `gorm:"not null" json:"book_id"`
	BookTitle   string    `json:"book_title"`
	BookAuthor  string    `json:"book_author"`
	BookCover   string    `json:"book_cover"`
	Price       float64   `gorm:"not null" json:"price"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	Subtotal    float64   `gorm:"not null" json:"subtotal"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Order Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Book  Book  `gorm:"foreignKey:BookID" json:"book,omitempty"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
