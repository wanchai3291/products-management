package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"products-management/internal/model"
	"products-management/internal/service"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) ListProducts(c *gin.Context) {
	products, err := h.service.ListProducts(c.Request.Context())
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, "products", products)
}

func (h *ProductHandler) GetProduct(c *gin.Context) {
	product, err := h.service.GetProduct(c.Request.Context(), c.Param("id"))
	if err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, "product", product)
}

func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		respondValidationError(c, err)
		return
	}
	if err := h.service.CreateProduct(c.Request.Context(), &product); err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusCreated, "product", product)
}

func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	var product model.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		respondValidationError(c, err)
		return
	}
	if err := h.service.UpdateProduct(c.Request.Context(), c.Param("id"), &product); err != nil {
		respondError(c, err)
		return
	}
	respondJSON(c, http.StatusOK, "product", product)
}

func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	if err := h.service.DeleteProduct(c.Request.Context(), c.Param("id")); err != nil {
		respondError(c, err)
		return
	}
	respondNoContent(c)
}
