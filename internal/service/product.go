package service

import (
	"products-management/internal/model"
)

type ProductService struct{}

func (s *ProductService) ListProducts() []model.Product {
	return []model.Product{
		{ID: 1, Name: "Product 1", Price: 10.0},
		{ID: 2, Name: "Product 2", Price: 20.0},
	}
}

func (s *ProductService) GetProduct(id int) *model.Product {
	for _, product := range s.ListProducts() {
		if product.ID == id {
			return &product
		}
	}
	return nil
}