package repository

import "github.com/jmoiron/sqlx"

type IRegistry interface {
	GetDB() *sqlx.DB
	Product() IProductRepository
}

type Registry struct {
	db      *sqlx.DB
	product IProductRepository
}

func NewRegistry(db *sqlx.DB) *Registry {
	return &Registry{
		db:      db,
		product: NewProductRepository(db),
	}
}

func (r *Registry) GetDB() *sqlx.DB {
	return r.db
}

func (r *Registry) Product() IProductRepository {
	return r.product
}
