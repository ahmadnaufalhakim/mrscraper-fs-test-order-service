package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	productErrors "github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/errors"

	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/models"
	"github.com/ahmadnaufalhakim/mrscraper-fs-test-order-service/services"
	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	service *services.OrderService
}

func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.CreateOrder(&order); err != nil {
		var productNotFoundErr *productErrors.ProductNotFoundError
		if errors.As(err, &productNotFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Failed to create order",
				"error":   err.Error(),
			})
			return
		}

		var productOutOfStockError *productErrors.ProductOutOfStockError
		if errors.As(err, &productOutOfStockError) {
			c.JSON(http.StatusConflict, gin.H{
				"message": "Failed to create order",
				"error":   err.Error(),
			})
			return
		}

		var productServiceErr *productErrors.ProductServiceError
		if errors.As(err, &productServiceErr) {
			statusCode := http.StatusInternalServerError
			if productServiceErr.StatusCode >= 400 && productServiceErr.StatusCode < 500 {
				statusCode = http.StatusBadRequest
			} else if productServiceErr.StatusCode >= 500 {
				statusCode = http.StatusServiceUnavailable
			}

			c.JSON(statusCode, gin.H{
				"message": "Product service error",
				"error":   err.Error(),
			})
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetOrdersByProductID(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("productId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid product ID",
			"error":   err.Error(),
		})
		return
	}

	orders, err := h.service.GetOrdersByProductID(uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if len(orders) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Orders with product id=%d not found", productID),
			"error":   "Not Found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}
