package handlers

import (
	"bookstore/api/dto"
	"bookstore/services"
	"bookstore/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *services.OrderService
}

func NewOrderHandler(orderService *services.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID, _ := c.Get("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	orders, total, err := h.orderService.GetByUserID(userID.(uint), page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", err)
		return
	}

	responses := make([]dto.OrderResponse, len(orders))
	for i, order := range orders {
		items := make([]dto.OrderItemResponse, len(order.OrderItems))
		for j, item := range order.OrderItems {
			items[j] = dto.OrderItemResponse{
				ID:        item.ID,
				BookID:    item.BookID,
				BookTitle: item.BookTitle,
				Price:     item.Price,
				Quantity:  item.Quantity,
			}
		}
		responses[i] = dto.OrderResponse{
			ID:           order.ID,
			OrderNo:      order.OrderNo,
			TotalAmount:  order.TotalAmount,
			Status:       string(order.Status),
			CreatedAt:    order.CreatedAt.Format("2006-01-02 15:04:05"),
			Items:        items,
		}
	}

	utils.SendPaginatedResponse(c, http.StatusOK, "Orders retrieved successfully", responses, page, pageSize, total)
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	order, err := h.orderService.GetByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Order not found", err)
		return
	}

	if order.UserID != userID.(uint) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
		return
	}

	items := make([]dto.OrderItemResponse, len(order.OrderItems))
	for i, item := range order.OrderItems {
		items[i] = dto.OrderItemResponse{
			ID:        item.ID,
			BookID:    item.BookID,
			BookTitle: item.BookTitle,
			Price:     item.Price,
			Quantity:  item.Quantity,
		}
	}

	c.JSON(http.StatusOK, dto.OrderResponse{
		ID:          order.ID,
		OrderNo:     order.OrderNo,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		CreatedAt:   order.CreatedAt.Format("2006-01-02 15:04:05"),
		Items:       items,
	})
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req dto.OrderCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	order, err := h.orderService.Create(userID.(uint), req.AddressID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create order", err)
		return
	}

	items := make([]dto.OrderItemResponse, len(order.OrderItems))
	for i, item := range order.OrderItems {
		items[i] = dto.OrderItemResponse{
			ID:        item.ID,
			BookID:    item.BookID,
			BookTitle: item.BookTitle,
			Price:     item.Price,
			Quantity:  item.Quantity,
		}
	}

	c.JSON(http.StatusCreated, dto.OrderResponse{
		ID:          order.ID,
		OrderNo:     order.OrderNo,
		TotalAmount: order.TotalAmount,
		Status:      string(order.Status),
		CreatedAt:   order.CreatedAt.Format("2006-01-02 15:04:05"),
		Items:       items,
	})
}

func (h *OrderHandler) PayOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	if err := h.orderService.Pay(uint(id), userID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to pay order", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order paid successfully"})
}
