package handlers

import (
	"bookstore/api/dto"
	"bookstore/models"
	"bookstore/services"
	"bookstore/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartService *services.CartService
}

func NewCartHandler(cartService *services.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	items, err := h.cartService.GetByUserID(userID.(uint))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch cart", err)
		return
	}

	responses := make([]dto.CartItemResponse, len(items))
	for i, item := range items {
		responses[i] = dto.CartItemResponse{
			ID:        item.ID,
			BookID:    item.BookID,
			BookTitle: item.Book.Title,
			Price:     item.Book.Price,
			Cover:     item.Book.Cover,
			Quantity:  item.Quantity,
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Cart retrieved successfully", responses)
}

func (h *CartHandler) AddToCart(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req dto.CartAddRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	item := &models.CartItem{
		UserID:   userID.(uint),
		BookID:   req.BookID,
		Quantity: req.Quantity,
	}

	if err := h.cartService.Add(item); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to add to cart", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Added to cart successfully"})
}

func (h *CartHandler) UpdateCartItem(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid cart item ID", err)
		return
	}

	var req dto.CartUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	if err := h.cartService.Update(uint(id), userID.(uint), req.Quantity); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update cart item", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart item updated successfully"})
}

func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid cart item ID", err)
		return
	}

	if err := h.cartService.Remove(uint(id), userID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to remove from cart", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Removed from cart successfully"})
}
