package model

import "time"

type OrderItem struct {
	ID        int    `db:"id" json:"id"`
	OrderID   int    `db:"order_id" json:"order_id"`
	SKU       string `db:"sku" json:"sku"`
	Qty       int    `db:"qty" json:"qty"`
	UnitPrice int64  `db:"unit_price" json:"unit_price"`
}

type SalesOrder struct {
	ID          int         `db:"id" json:"id"`
	Customer    string      `db:"customer" json:"customer"`
	Status      string      `db:"status" json:"status"`
	Total       int64       `db:"total" json:"total"`
	CreatedAt   time.Time   `db:"created_at" json:"created_at"`
	CancelledAt *time.Time  `db:"cancelled_at" json:"cancelled_at"`
	Items       []OrderItem `db:"-" json:"items"`
}

type CreateOrderItemInput struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type CreateOrderInput struct {
	Customer string                 `json:"customer"`
	Items    []CreateOrderItemInput `json:"items"`
}

type OrderListQuery struct {
	Page  int
	Limit int
}

type OrderListResult struct {
	Data  []SalesOrder `json:"data"`
	Page  int          `json:"page"`
	Limit int          `json:"limit"`
	Total int64        `json:"total"`
}
