package handler

import (
	"net/http"
	"strconv"

	"products-management/model"

	"github.com/gin-gonic/gin"
)

var products = []model.Product{
	{ID: 1, Name: "Laptop Pro", Category: "Electronics", Price: 1299.99, Stock: 15},
	{ID: 2, Name: "Wireless Mouse", Category: "Electronics", Price: 29.99, Stock: 100},
	{ID: 3, Name: "Standing Desk", Category: "Furniture", Price: 499.00, Stock: 8},
	{ID: 4, Name: "Notebook Set", Category: "Stationery", Price: 12.50, Stock: 200},
	{ID: 5, Name: "Coffee Mug", Category: "Kitchen", Price: 9.99, Stock: 50},
}

func ListProducts(c *gin.Context) {
	category := c.Query("category")
	if category == "" {
		c.JSON(http.StatusOK, gin.H{"data": products, "total": len(products)})
		return
	}

	var filtered []model.Product
	for _, p := range products {
		if p.Category == category {
			filtered = append(filtered, p)
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": filtered, "total": len(filtered)})
}

func GetProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	for _, p := range products {
		if p.ID == id {
			c.JSON(http.StatusOK, p)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
}

func CreateProduct(c *gin.Context) {
	var input model.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input.ID = len(products) + 1
	products = append(products, input)
	c.JSON(http.StatusCreated, input)
}

func UpdateProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var input model.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, p := range products {
		if p.ID == id {
			input.ID = id
			products[i] = input
			c.JSON(http.StatusOK, input)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
}

func DeleteProduct(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	for i, p := range products {
		if p.ID == id {
			products = append(products[:i], products[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "product deleted"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
}
