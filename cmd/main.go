package main

import (
	"github.com/gin-gonic/gin"
	"products-management/internal/config"
	"products-management/internal/handler"
	"products-management/internal/router"
	"products-management/internal/service"
)

func main() {
	cfg := config.Load()
	r := gin.Default()

	productService := &service.ProductService{}
	productHandler := handler.NewProductHandler(productService)

	router.SetupRoutes(r, productHandler)

	r.Run(":" + cfg.Port)
}
