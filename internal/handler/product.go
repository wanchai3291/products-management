package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"products-management/internal/service"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	products := h.service.ListProducts()
	c.JSON(200, gin.H{
		"products": products,
	})
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid product id"})
		return
	}
	product := h.service.GetProduct(id)
	if product == nil {
		c.JSON(404, gin.H{"error": "Product not found"})
		return
	}
	c.JSON(200, gin.H{"product": product})
}