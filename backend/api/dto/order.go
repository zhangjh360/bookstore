package dto

type CreateOrderRequest struct {
	AddressID uint   `json:"address_id" binding:"required"`
	Remark    string `json:"remark"`
}

type OrderCreateRequest struct {
	AddressID uint   `json:"address_id" binding:"required"`
	Remark    string `json:"remark"`
}

type OrderResponse struct {
	ID            uint             `json:"id"`
	OrderNo       string           `json:"order_no"`
	Status        string           `json:"status"`
	TotalAmount   float64          `json:"total_amount"`
	PaymentMethod string           `json:"payment_method"`
	PaymentTime   *string          `json:"payment_time"`
	ShipmentTime  *string          `json:"shipment_time"`
	ReceiverName  string           `json:"receiver_name"`
	ReceiverPhone string           `json:"receiver_phone"`
	Address       string           `json:"address"`
	Remark        string           `json:"remark"`
	OrderItems    []OrderItemResponse `json:"order_items"`
	Items         []OrderItemResponse `json:"items,omitempty"`
	CreatedAt     string           `json:"created_at"`
}

type OrderItemResponse struct {
	ID         uint    `json:"id"`
	BookID     uint    `json:"book_id"`
	BookTitle  string  `json:"book_title"`
	BookAuthor string  `json:"book_author"`
	BookCover  string  `json:"book_cover"`
	Price      float64 `json:"price"`
	Quantity   int     `json:"quantity"`
	Subtotal   float64 `json:"subtotal"`
}

type OrderListQuery struct {
	Page   int    `form:"page"`
	Status string `form:"status"`
}

type OrderPayRequest struct {
	PaymentMethod string `json:"payment_method" binding:"required"`
}
