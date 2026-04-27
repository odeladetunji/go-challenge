package models

import (
	"gorm.io/gorm"
)

type ProductsRepository interface {
	GetAllProducts(offset, limit int, category string, maxPrice float64) ([]Product, int64, error)
	GetProductByCode(code string) (*Product, error)
}

type productsRepository struct {
	db *gorm.DB
}

func NewProductsRepository(db *gorm.DB) ProductsRepository {
	return &productsRepository{
		db: db,
	}
}

func (r *productsRepository) GetAllProducts(offset, limit int, category string, maxPrice float64) ([]Product, int64, error) {
	var products []Product
	var total int64

	query := r.db.Model(&Product{})

	if category != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.name = ?", category)
	}

	if maxPrice > 0 {
		query = query.Where("price < ?", maxPrice)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.Preload("Category").
		Preload("Variants").
		Offset(offset).
		Limit(limit).
		Find(&products).Error

	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productsRepository) GetProductByCode(code string) (*Product, error) {
	var product Product
	err := r.db.Preload("Category").Preload("Variants").Where("code = ?", code).First(&product).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}
