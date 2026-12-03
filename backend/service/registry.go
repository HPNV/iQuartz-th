package service

import "stockflow/backend/repository"

type IRegistry interface {
}

type Registry struct {
}

func NewRegistry(repo repository.IRegistry) *Registry {
	return &Registry{}
}
