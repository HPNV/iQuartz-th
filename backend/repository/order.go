package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"stockflow/backend/constant"
	"stockflow/backend/model"
)

type IOrderRepository interface {
	Create(ctx context.Context, input model.CreateOrderInput) (*model.SalesOrder, error)
	List(ctx context.Context, query model.OrderListQuery) ([]model.SalesOrder, int64, error)
	FindByID(ctx context.Context, id int) (*model.SalesOrder, error)
	Cancel(ctx context.Context, id int) (*model.SalesOrder, error)
}

type orderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) IOrderRepository {
	return &orderRepository{db: db}
}

type orderProduct struct {
	ID    int    `db:"id"`
	SKU   string `db:"sku"`
	Price int64  `db:"price"`
	Stock int    `db:"stock"`
}

const orderSelect = `
	SELECT id, customer, status, total, created_at, cancelled_at
	FROM sales_orders`

func (r *orderRepository) Create(ctx context.Context, input model.CreateOrderInput) (*model.SalesOrder, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin create order tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	skus := make([]string, 0, len(input.Items))
	for _, item := range input.Items {
		skus = append(skus, item.SKU)
	}

	products := make([]orderProduct, 0, len(skus))
	if err := tx.SelectContext(ctx, &products, `
		SELECT id, sku, price, stock
		FROM products
		WHERE sku = ANY($1)
		ORDER BY id
		FOR UPDATE`, pq.Array(skus),
	); err != nil {
		return nil, fmt.Errorf("lock ordered products: %w", err)
	}

	bySKU := make(map[string]orderProduct, len(products))
	for _, product := range products {
		bySKU[product.SKU] = product
	}

	missing := make([]string, 0)
	for _, item := range input.Items {
		if _, found := bySKU[item.SKU]; !found {
			missing = append(missing, item.SKU)
		}
	}
	if len(missing) > 0 {
		return nil, constant.ErrUnknownSKU{SKUs: missing}
	}

	var total int64
	for _, item := range input.Items {
		product := bySKU[item.SKU]
		if product.Stock < item.Qty {
			return nil, constant.ErrInsufficientStock{SKU: item.SKU, Available: product.Stock}
		}
		total += int64(item.Qty) * product.Price
	}

	var orderID int
	if err := tx.GetContext(ctx, &orderID, `
		INSERT INTO sales_orders (customer, status, total)
		VALUES ($1, $2, $3)
		RETURNING id`, input.Customer, constant.OrderStatusCreated, total,
	); err != nil {
		return nil, fmt.Errorf("create sales order: %w", err)
	}

	for _, item := range input.Items {
		product := bySKU[item.SKU]

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
			VALUES ($1, $2, $3, $4)`, orderID, item.SKU, item.Qty, product.Price,
		); err != nil {
			return nil, fmt.Errorf("create sales order item: %w", err)
		}

		result, err := tx.ExecContext(ctx, `
			UPDATE products
			SET stock = stock - $1
			WHERE id = $2 AND stock >= $1`, item.Qty, product.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("decrement product stock: %w", err)
		}

		affected, err := result.RowsAffected()
		if err != nil {
			return nil, fmt.Errorf("decrement product stock rows affected: %w", err)
		}
		if affected == 0 {
			return nil, constant.ErrInsufficientStock{SKU: item.SKU, Available: product.Stock}
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			VALUES ($1, $2, $3, $4)`,
			product.ID, constant.MovementTypeOut, item.Qty, fmt.Sprintf("Sales order #%d", orderID),
		); err != nil {
			return nil, fmt.Errorf("write order stock movement: %w", err)
		}
	}

	order, err := loadOrder(ctx, tx, orderID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit create order tx: %w", err)
	}

	return order, nil
}

func (r *orderRepository) FindByID(ctx context.Context, id int) (*model.SalesOrder, error) {
	return loadOrder(ctx, r.db, id)
}

func (r *orderRepository) List(ctx context.Context, query model.OrderListQuery) ([]model.SalesOrder, int64, error) {
	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT count(*) FROM sales_orders"); err != nil {
		return nil, 0, fmt.Errorf("count sales orders: %w", err)
	}

	orders := make([]model.SalesOrder, 0)
	if err := r.db.SelectContext(ctx, &orders,
		orderSelect+" ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2",
		query.Limit, (query.Page-1)*query.Limit,
	); err != nil {
		return nil, 0, fmt.Errorf("list sales orders: %w", err)
	}

	if len(orders) == 0 {
		return orders, total, nil
	}

	orders, err := attachOrderItems(ctx, r.db, orders)
	if err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepository) Cancel(ctx context.Context, id int) (*model.SalesOrder, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin cancel order tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	err = tx.GetContext(ctx, &status, `
		SELECT status
		FROM sales_orders
		WHERE id = $1
		FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, constant.ErrOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock sales order: %w", err)
	}
	if status == constant.OrderStatusCancelled {
		return nil, constant.ErrOrderCancelled
	}

	items := make([]model.OrderItem, 0)
	if err := tx.SelectContext(ctx, &items, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id`, id,
	); err != nil {
		return nil, fmt.Errorf("list sales order items: %w", err)
	}

	for _, item := range items {
		if _, err := tx.ExecContext(ctx, `
			UPDATE products
			SET stock = stock + $1
			WHERE sku = $2`, item.Qty, item.SKU,
		); err != nil {
			return nil, fmt.Errorf("restore product stock: %w", err)
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			SELECT id, $1, $2, $3 FROM products WHERE sku = $4`,
			constant.MovementTypeIn, item.Qty, fmt.Sprintf("Cancelled sales order #%d", id), item.SKU,
		); err != nil {
			return nil, fmt.Errorf("write cancellation stock movement: %w", err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE sales_orders
		SET status = $1, cancelled_at = now()
		WHERE id = $2`, constant.OrderStatusCancelled, id,
	); err != nil {
		return nil, fmt.Errorf("cancel sales order: %w", err)
	}

	order, err := loadOrder(ctx, tx, id)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit cancel order tx: %w", err)
	}

	return order, nil
}

func loadOrder(ctx context.Context, ext sqlx.ExtContext, id int) (*model.SalesOrder, error) {
	var order model.SalesOrder
	err := sqlx.GetContext(ctx, ext, &order, orderSelect+" WHERE id = $1", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, constant.ErrOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find sales order: %w", err)
	}

	items := make([]model.OrderItem, 0)
	if err := sqlx.SelectContext(ctx, ext, &items, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = $1
		ORDER BY id`, id,
	); err != nil {
		return nil, fmt.Errorf("list sales order items: %w", err)
	}
	order.Items = items

	return &order, nil
}

func attachOrderItems(ctx context.Context, ext sqlx.ExtContext, orders []model.SalesOrder) ([]model.SalesOrder, error) {
	ids := make([]int, 0, len(orders))
	for _, order := range orders {
		ids = append(ids, order.ID)
	}

	items := make([]model.OrderItem, 0)
	if err := sqlx.SelectContext(ctx, ext, &items, `
		SELECT id, order_id, sku, qty, unit_price
		FROM sales_order_items
		WHERE order_id = ANY($1)
		ORDER BY id`, pq.Array(ids),
	); err != nil {
		return nil, fmt.Errorf("list sales order items: %w", err)
	}

	itemsByOrder := make(map[int][]model.OrderItem, len(orders))
	for _, item := range items {
		itemsByOrder[item.OrderID] = append(itemsByOrder[item.OrderID], item)
	}

	for index := range orders {
		orderItems := itemsByOrder[orders[index].ID]
		if orderItems == nil {
			orderItems = []model.OrderItem{}
		}
		orders[index].Items = orderItems
	}

	return orders, nil
}
