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

type AddressHandler struct {
	addressService *services.AddressService
}

func NewAddressHandler(addressService *services.AddressService) *AddressHandler {
	return &AddressHandler{addressService: addressService}
}

func (h *AddressHandler) GetAddresses(c *gin.Context) {
	userID, _ := c.Get("userID")

	addresses, err := h.addressService.GetByUserID(userID.(uint))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch addresses", err)
		return
	}

	responses := make([]dto.AddressResponse, len(addresses))
	for i, addr := range addresses {
		responses[i] = dto.AddressResponse{
			ID:           addr.ID,
			Name:         addr.Name,
			Phone:        addr.Phone,
			Province:     addr.Province,
			City:         addr.City,
			District:     addr.District,
			Detail:       addr.Detail,
			IsDefault:    addr.IsDefault,
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Addresses retrieved successfully", responses)
}

func (h *AddressHandler) GetAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid address ID", err)
		return
	}

	address, err := h.addressService.GetByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Address not found", err)
		return
	}

	if address.UserID != userID.(uint) {
		utils.ErrorResponse(c, http.StatusForbidden, "Access denied", nil)
		return
	}

	c.JSON(http.StatusOK, dto.AddressResponse{
		ID:        address.ID,
		Name:      address.Name,
		Phone:     address.Phone,
		Province:  address.Province,
		City:      address.City,
		District:  address.District,
		Detail:    address.Detail,
		IsDefault: address.IsDefault,
	})
}

func (h *AddressHandler) CreateAddress(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req dto.AddressCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	address := &models.Address{
		UserID:  userID.(uint),
		Name:     req.Name,
		Phone:    req.Phone,
		Province: req.Province,
		City:     req.City,
		District: req.District,
		Detail:   req.Detail,
		IsDefault: req.IsDefault,
	}

	if err := h.addressService.Create(address); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create address", err)
		return
	}

	c.JSON(http.StatusCreated, dto.AddressResponse{
		ID:        address.ID,
		Name:      address.Name,
		Phone:     address.Phone,
		Province:  address.Province,
		City:      address.City,
		District:  address.District,
		Detail:    address.Detail,
		IsDefault: address.IsDefault,
	})
}

func (h *AddressHandler) UpdateAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid address ID", err)
		return
	}

	var req dto.AddressUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request", err)
		return
	}

	address := &models.Address{
		Name:      req.Name,
		Phone:     req.Phone,
		Province:  req.Province,
		City:      req.City,
		District:  req.District,
		Detail:    req.Detail,
		IsDefault: req.IsDefault,
	}

	if err := h.addressService.Update(uint(id), userID.(uint), address); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update address", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Address updated successfully"})
}

func (h *AddressHandler) DeleteAddress(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid address ID", err)
		return
	}

	if err := h.addressService.Delete(uint(id), userID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete address", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Address deleted successfully"})
}

func (h *AddressHandler) SetDefault(c *gin.Context) {
	userID, _ := c.Get("userID")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid address ID", err)
		return
	}

	if err := h.addressService.SetDefault(uint(id), userID.(uint)); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to set default address", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Default address updated successfully"})
}
