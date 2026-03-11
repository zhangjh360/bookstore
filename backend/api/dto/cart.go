package dto

type CartItemResponse struct {
	ID        uint         `json:"id"`
	BookID    uint         `json:"book_id"`
	BookTitle string       `json:"book_title"`
	Price     float64      `json:"price"`
	Cover     string       `json:"cover"`
	Quantity  int          `json:"quantity"`
	Book      BookResponse `json:"book"`
	CreatedAt string       `json:"created_at"`
}

type AddToCartRequest struct {
	BookID   uint `json:"book_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

type CartAddRequest struct {
	BookID   uint `json:"book_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

type UpdateCartRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

type CartUpdateRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}
