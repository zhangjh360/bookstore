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

type AdminHandler struct {
	orderService  *services.OrderService
	auditService  *services.AuditLogService
	bookService   *services.BookService
}

func NewAdminHandler(orderService *services.OrderService, auditService *services.AuditLogService, bookService *services.BookService) *AdminHandler {
	return &AdminHandler{
		orderService: orderService,
		auditService: auditService,
		bookService:  bookService,
	}
}

func (h *AdminHandler) GetAllOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	orders, total, err := h.orderService.GetAll(page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", err)
		return
	}

	responses := make([]dto.OrderResponse, len(orders))
	for i, order := range orders {
		items := make([]dto.OrderItemResponse, len(order.Items))
		for j, item := range order.Items {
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
			UserID:       order.UserID,
			TotalAmount:  order.TotalAmount,
			Status:       string(order.Status),
			CreatedAt:    order.CreatedAt.Format("2006-01-02 15:04:05"),
			Items:        items,
		}
	}

	utils.PaginatedResponse(c, http.StatusOK, "Orders retrieved successfully", responses, page, pageSize, total)
}

func (h *AdminHandler) ShipOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	adminID, _ := c.Get("userID")

	if err := h.orderService.UpdateStatus(uint(id), models.OrderStatusShipped, adminID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to ship order", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order shipped successfully"})
}

func (h *AdminHandler) CancelOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	adminID, _ := c.Get("userID")

	if err := h.orderService.UpdateStatus(uint(id), models.OrderStatusCancelled, adminID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to cancel order", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order cancelled successfully"})
}

func (h *AdminHandler) GetAuditLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	logs, total, err := h.auditService.GetAll(page, pageSize)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch audit logs", err)
		return
	}

	responses := make([]dto.AuditLogResponse, len(logs))
	for i, log := range logs {
		responses[i] = dto.AuditLogResponse{
			ID:         log.ID,
			UserID:     log.UserID,
			Username:   log.Username,
			Action:     string(log.Action),
			Resource:   log.Resource,
			ResourceID: log.ResourceID,
			Details:    log.Details,
			IPAddress:  log.IPAddress,
			CreatedAt:  log.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	utils.PaginatedResponse(c, http.StatusOK, "Audit logs retrieved successfully", responses, page, pageSize, total)
}
