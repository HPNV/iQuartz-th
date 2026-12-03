package service

import "stockflow/backend/repository"

type IRegistry interface {
	Product() IProductService
	Order() IOrderService
}

type Registry struct {
	product IProductService
	order   IOrderService
}

func NewRegistry(repo repository.IRegistry) *Registry {
	return &Registry{
		product: NewProductService(repo.Product()),
		order:   NewOrderService(repo.Order()),
	}
}

func (r *Registry) Product() IProductService {
	return r.product
}

func (r *Registry) Order() IOrderService {
	return r.order
}
