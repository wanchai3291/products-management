package router

import (
	"github.com/gin-gonic/gin"
	"products-management/internal/handler"
)

func SetupRoutes(r *gin.Engine, productHandler *handler.ProductHandler) {
	r.GET("/products", productHandler.ListProducts)
	r.GET("/products/:id", productHandler.GetProduct)
}