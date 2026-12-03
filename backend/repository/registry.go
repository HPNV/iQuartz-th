package repository

import "github.com/jmoiron/sqlx"

type IRegistry interface {
	GetDB() *sqlx.DB
	Product() IProductRepository
	Order() IOrderRepository
}

type Registry struct {
	db      *sqlx.DB
	product IProductRepository
	order   IOrderRepository
}

func NewRegistry(db *sqlx.DB) *Registry {
	return &Registry{
		db:      db,
		product: NewProductRepository(db),
		order:   NewOrderRepository(db),
	}
}

func (r *Registry) GetDB() *sqlx.DB {
	return r.db
}

func (r *Registry) Product() IProductRepository {
	return r.product
}

func (r *Registry) Order() IOrderRepository {
	return r.order
}
