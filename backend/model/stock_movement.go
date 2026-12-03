package model

import "time"

type StockMovement struct {
	ID        int       `db:"id" json:"id"`
	ProductID int       `db:"product_id" json:"product_id"`
	Type      string    `db:"type" json:"type"`
	Qty       int       `db:"qty" json:"qty"`
	Note      *string   `db:"note" json:"note"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type AdjustStockInput struct {
	Type string `json:"type"`
	Qty  int    `json:"qty"`
	Note string `json:"note"`
}

type StockAdjustmentResult struct {
	Product  Product       `json:"product"`
	Movement StockMovement `json:"movement"`
}
