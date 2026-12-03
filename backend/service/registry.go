package service

import "stockflow/backend/repository"

type IRegistry interface {
	Product() IProductService
}

type Registry struct {
	product IProductService
}

func NewRegistry(repo repository.IRegistry) *Registry {
	return &Registry{
		product: NewProductService(repo.Product()),
	}
}

func (r *Registry) Product() IProductService {
	return r.product
}
