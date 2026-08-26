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
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("failed to disconnect from mongodb: %v", err)
		}
	}()

	collection := client.Database(cfg.MongoDB).Collection("products")

	productRepo := repository.NewProductRepository(collection)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	r := gin.Default()
	router.SetupRoutes(r, productHandler)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
