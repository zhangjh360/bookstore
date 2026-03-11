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
	orderService *services.OrderService
	auditService *services.AuditLogService
}

func NewAdminHandler(orderService *services.OrderService, auditService *services.AuditLogService) *AdminHandler {
	return &AdminHandler{
		orderService: orderService,
		auditService: auditService,
	}
}

func (h *AdminHandler) GetAllOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	orders, total, err := h.orderService.ListOrders(page, pageSize, status, "")
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch orders", err)
		return
	}

	responses := make([]dto.OrderResponse, len(orders))
	for i, order := range orders {
		items := make([]dto.OrderItemResponse, len(order.OrderItems))
		for j, item := range order.OrderItems {
			items[j] = dto.OrderItemResponse{
				ID:         item.ID,
				BookID:     item.BookID,
				BookTitle:  item.BookTitle,
				BookAuthor: item.BookAuthor,
				BookCover:  item.BookCover,
				Price:      item.Price,
				Quantity:   item.Quantity,
				Subtotal:   item.Subtotal,
			}
		}

		paymentTime := ""
		if order.PaymentTime != nil {
			paymentTime = order.PaymentTime.Format("2006-01-02 15:04:05")
		}
		shipmentTime := ""
		if order.ShipmentTime != nil {
			shipmentTime = order.ShipmentTime.Format("2006-01-02 15:04:05")
		}

		responses[i] = dto.OrderResponse{
			ID:            order.ID,
			OrderNo:       order.OrderNo,
			Status:        string(order.Status),
			TotalAmount:   order.TotalAmount,
			PaymentMethod: order.PaymentMethod,
			PaymentTime:   &paymentTime,
			ShipmentTime:  &shipmentTime,
			ReceiverName:  order.ReceiverName,
			ReceiverPhone: order.ReceiverPhone,
			Address:       order.Address,
			Remark:        order.Remark,
			OrderItems:    items,
			CreatedAt:     order.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	utils.SendPaginatedResponse(c, http.StatusOK, "Orders retrieved successfully", responses, page, pageSize, total)
}

func (h *AdminHandler) ShipOrder(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid order ID", err)
		return
	}

	userID, _ := c.Get("userID")
	username, _ := c.Get("username")

	currentUser := &models.User{
		ID:       userID.(uint),
		Username: username.(string),
	}

	if _, err := h.orderService.ShipOrder(uint(id), currentUser); err != nil {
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

	userID, _ := c.Get("userID")
	username, _ := c.Get("username")

	currentUser := &models.User{
		ID:       userID.(uint),
		Username: username.(string),
	}

	if _, err := h.orderService.CancelOrder(uint(id), 0, currentUser, true); err != nil {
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

	utils.SendPaginatedResponse(c, http.StatusOK, "Audit logs retrieved successfully", responses, page, pageSize, total)
}
