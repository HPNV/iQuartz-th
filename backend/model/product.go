package model

import "time"

type Product struct {
	ID             int        `db:"id" json:"id"`
	SKU            string     `db:"sku" json:"sku"`
	Name           string     `db:"name" json:"name"`
	Price          int64      `db:"price" json:"price"`
	Stock          int        `db:"stock" json:"stock"`
	IsActive       bool       `db:"is_active" json:"is_active"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	LastMovementAt *time.Time `db:"last_movement_at" json:"last_movement_at"`
}

type ProductListQuery struct {
	Search string
	Page   int
	Limit  int
}

type ProductListResult struct {
	Data  []Product `json:"data"`
	Page  int       `json:"page"`
	Limit int       `json:"limit"`
	Total int64     `json:"total"`
}

type CreateProductInput struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int64 `json:"price"`
	Stock    *int   `json:"stock"`
	IsActive *bool  `json:"is_active"`
}

type UpdateProductInput struct {
	SKU      *string `json:"sku"`
	Name     *string `json:"name"`
	Price    *int64  `json:"price"`
	IsActive *bool   `json:"is_active"`
}

func (u UpdateProductInput) HasChanges() bool {
	return u.SKU != nil || u.Name != nil || u.Price != nil || u.IsActive != nil
}
