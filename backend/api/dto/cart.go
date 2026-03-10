package dto

type CartItemResponse struct {
	ID        uint         `json:"id"`
	BookID    uint         `json:"book_id"`
	Quantity  int          `json:"quantity"`
	Book      BookResponse `json:"book"`
	CreatedAt string       `json:"created_at"`
}

type AddToCartRequest struct {
	BookID   uint `json:"book_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"required,min=1"`
}

type UpdateCartRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}
