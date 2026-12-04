package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"stockflow/backend/constant"
	"stockflow/backend/model"
)

func TestOrderCreateInsufficientStockWritesNothing(t *testing.T) {
	db := setupTestDB(t)
	repo := NewOrderRepository(db)

	plentyID := insertProduct(t, db, "SF-001", 250000, 10)
	scarceID := insertProduct(t, db, "SF-002", 180000, 2)

	_, err := repo.Create(context.Background(), model.CreateOrderInput{
		Customer: "Overdraw",
		Items: []model.CreateOrderItemInput{
			{SKU: "SF-001", Qty: 1},
			{SKU: "SF-002", Qty: 5},
		},
	})

	var insufficient constant.ErrInsufficientStock
	if !errors.As(err, &insufficient) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}
	if insufficient.SKU != "SF-002" {
		t.Errorf("expected the failing sku to be SF-002, got %q", insufficient.SKU)
	}
	if insufficient.Available != 2 {
		t.Errorf("expected 2 available, got %d", insufficient.Available)
	}

	if stock := productStock(t, db, plentyID); stock != 10 {
		t.Errorf("stock of the sufficient line changed to %d, want 10", stock)
	}
	if stock := productStock(t, db, scarceID); stock != 2 {
		t.Errorf("stock of the insufficient line changed to %d, want 2", stock)
	}

	if count := countRows(t, db, "SELECT count(*) FROM sales_orders"); count != 0 {
		t.Errorf("expected no sales order to be written, found %d", count)
	}
	if count := countRows(t, db, "SELECT count(*) FROM sales_order_items"); count != 0 {
		t.Errorf("expected no order item to be written, found %d", count)
	}
	if count := countRows(t, db, "SELECT count(*) FROM stock_movements"); count != 0 {
		t.Errorf("expected no stock movement to be written, found %d", count)
	}
}

func TestOrderCreateUnknownSKUWritesNothing(t *testing.T) {
	db := setupTestDB(t)
	repo := NewOrderRepository(db)

	productID := insertProduct(t, db, "SF-001", 250000, 10)

	_, err := repo.Create(context.Background(), model.CreateOrderInput{
		Customer: "Ghost",
		Items: []model.CreateOrderItemInput{
			{SKU: "SF-001", Qty: 1},
			{SKU: "SF-404", Qty: 1},
		},
	})

	var unknownSKU constant.ErrUnknownSKU
	if !errors.As(err, &unknownSKU) {
		t.Fatalf("expected ErrUnknownSKU, got %v", err)
	}
	if len(unknownSKU.SKUs) != 1 || unknownSKU.SKUs[0] != "SF-404" {
		t.Errorf("expected the unknown sku SF-404, got %v", unknownSKU.SKUs)
	}

	if stock := productStock(t, db, productID); stock != 10 {
		t.Errorf("stock changed to %d, want 10", stock)
	}
	if count := countRows(t, db, "SELECT count(*) FROM sales_orders"); count != 0 {
		t.Errorf("expected no sales order to be written, found %d", count)
	}
}

func TestOrderCreateWritesMovementAndUpdatesStock(t *testing.T) {
	db := setupTestDB(t)
	repo := NewOrderRepository(db)

	kopiID := insertProduct(t, db, "SF-001", 250000, 10)
	gulaID := insertProduct(t, db, "SF-004", 45000, 5)

	order, err := repo.Create(context.Background(), model.CreateOrderInput{
		Customer: "Budi Santoso",
		Items: []model.CreateOrderItemInput{
			{SKU: "SF-001", Qty: 3},
			{SKU: "SF-004", Qty: 2},
		},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	wantTotal := int64(3*250000) + int64(2*45000)
	if order.Total != wantTotal {
		t.Errorf("total is %d, want %d", order.Total, wantTotal)
	}
	if order.Status != constant.OrderStatusCreated {
		t.Errorf("status is %q, want %q", order.Status, constant.OrderStatusCreated)
	}
	if len(order.Items) != 2 {
		t.Fatalf("expected 2 order items, got %d", len(order.Items))
	}

	unitPrices := map[string]int64{}
	for _, item := range order.Items {
		unitPrices[item.SKU] = item.UnitPrice
	}
	if unitPrices["SF-001"] != 250000 || unitPrices["SF-004"] != 45000 {
		t.Errorf("unit prices were not taken from the product rows: %v", unitPrices)
	}

	if stock := productStock(t, db, kopiID); stock != 7 {
		t.Errorf("stock of SF-001 is %d, want 7", stock)
	}
	if stock := productStock(t, db, gulaID); stock != 3 {
		t.Errorf("stock of SF-004 is %d, want 3", stock)
	}

	if count := countRows(t, db, "SELECT count(*) FROM stock_movements WHERE type = 'out'"); count != 2 {
		t.Errorf("expected 2 outgoing movements, got %d", count)
	}

	note := fmt.Sprintf("Sales order #%d", order.ID)
	if count := countRows(t, db, "SELECT count(*) FROM stock_movements WHERE note = $1", note); count != 2 {
		t.Errorf("expected both movements to be tagged %q, found %d", note, count)
	}
}

func TestOrderCancelRestoresStock(t *testing.T) {
	db := setupTestDB(t)
	repo := NewOrderRepository(db)

	productID := insertProduct(t, db, "SF-001", 250000, 10)

	order, err := repo.Create(context.Background(), model.CreateOrderInput{
		Customer: "Rina Wijaya",
		Items:    []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 4}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if stock := productStock(t, db, productID); stock != 6 {
		t.Fatalf("stock after order is %d, want 6", stock)
	}

	cancelled, err := repo.Cancel(context.Background(), order.ID)
	if err != nil {
		t.Fatalf("cancel order: %v", err)
	}
	if cancelled.Status != constant.OrderStatusCancelled {
		t.Errorf("status is %q, want %q", cancelled.Status, constant.OrderStatusCancelled)
	}
	if cancelled.CancelledAt == nil {
		t.Error("expected cancelled_at to be set")
	}
	if stock := productStock(t, db, productID); stock != 10 {
		t.Errorf("stock after cancel is %d, want 10", stock)
	}
	if count := countRows(t, db, "SELECT count(*) FROM stock_movements WHERE type = 'in'"); count != 1 {
		t.Errorf("expected 1 incoming movement from the cancel, got %d", count)
	}

	_, err = repo.Cancel(context.Background(), order.ID)
	if !errors.Is(err, constant.ErrOrderCancelled) {
		t.Errorf("expected ErrOrderCancelled on the second cancel, got %v", err)
	}
	if stock := productStock(t, db, productID); stock != 10 {
		t.Errorf("stock after the rejected cancel is %d, want 10", stock)
	}
}

func TestOrderCreateConcurrentNeverOversells(t *testing.T) {
	db := setupTestDB(t)
	repo := NewOrderRepository(db)

	const initialStock = 10
	const attempts = 20

	productID := insertProduct(t, db, "SF-001", 10000, initialStock)

	var waitGroup sync.WaitGroup
	var mutex sync.Mutex
	succeeded := 0
	rejected := 0
	unexpected := 0

	for attempt := 0; attempt < attempts; attempt++ {
		waitGroup.Add(1)

		go func(index int) {
			defer waitGroup.Done()

			_, err := repo.Create(context.Background(), model.CreateOrderInput{
				Customer: fmt.Sprintf("racer-%d", index),
				Items:    []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 1}},
			})

			var insufficient constant.ErrInsufficientStock

			mutex.Lock()
			defer mutex.Unlock()

			switch {
			case err == nil:
				succeeded++
			case errors.As(err, &insufficient):
				rejected++
			default:
				unexpected++
			}
		}(attempt)
	}

	waitGroup.Wait()

	if unexpected != 0 {
		t.Errorf("expected only success or insufficient stock, got %d other errors", unexpected)
	}
	if succeeded != initialStock {
		t.Errorf("%d orders succeeded, want exactly %d", succeeded, initialStock)
	}
	if rejected != attempts-initialStock {
		t.Errorf("%d orders were rejected, want exactly %d", rejected, attempts-initialStock)
	}
	if stock := productStock(t, db, productID); stock != 0 {
		t.Errorf("stock ended at %d, want 0", stock)
	}
	if count := countRows(t, db, "SELECT count(*) FROM sales_orders"); count != initialStock {
		t.Errorf("%d orders were written, want %d", count, initialStock)
	}
	if count := countRows(t, db, "SELECT count(*) FROM stock_movements WHERE type = 'out'"); count != initialStock {
		t.Errorf("%d outgoing movements were written, want %d", count, initialStock)
	}
}
