package repository

import "github.com/jmoiron/sqlx"

type IRegistry interface {
	GetDB() *sqlx.DB
}

type Registry struct {
	db *sqlx.DB
}

func NewRegistry(db *sqlx.DB) *Registry {
	return &Registry{
		db: db,
	}
}

func (r *Registry) GetDB() *sqlx.DB {
	return r.db
}
