package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"products-management/internal/config"
	"products-management/internal/db"
	"products-management/internal/handler"
	"products-management/internal/repository"
	"products-management/internal/router"
	"products-management/internal/service"
)

func main() {
	cfg := config.Load()

	client, err := db.Connect(cfg.MongoURI)
	if err != nil {
		log.Fatalf("failed to connect to mongodb: %v", err)
	}
	defer client.Disconnect(context.Background())

	collection := client.Database(cfg.MongoDB).Collection("products")

	productRepo := repository.NewProductRepository(collection)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	r := gin.Default()
	router.SetupRoutes(r, productHandler)

	r.Run(":" + cfg.Port)
}
