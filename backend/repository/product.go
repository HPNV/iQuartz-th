package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"stockflow/backend/constant"
	"stockflow/backend/model"
)

type IProductRepository interface {
	List(ctx context.Context, query model.ProductListQuery) ([]model.Product, int64, error)
	FindByID(ctx context.Context, id int) (*model.Product, error)
	FindBySKU(ctx context.Context, sku string) (*model.Product, error)
	Create(ctx context.Context, input model.CreateProductInput) (*model.Product, error)
	Update(ctx context.Context, id int, input model.UpdateProductInput) (*model.Product, error)
	Delete(ctx context.Context, id int) error
	ListMovements(ctx context.Context, productID int) ([]model.StockMovement, error)
	AdjustStock(ctx context.Context, productID int, movementType string, qty int, note *string) (*model.StockAdjustmentResult, error)
}

type productRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) IProductRepository {
	return &productRepository{db: db}
}

const productSelect = `
	SELECT p.id, p.sku, p.name, p.price, p.stock, p.is_active, p.created_at,
	       lm.last_movement_at
	FROM products p
	LEFT JOIN LATERAL (
		SELECT max(sm.created_at) AS last_movement_at
		FROM stock_movements sm
		WHERE sm.product_id = p.id
	) lm ON TRUE`

func (r *productRepository) List(ctx context.Context, query model.ProductListQuery) ([]model.Product, int64, error) {
	args := []any{}
	conditions := ""

	if query.Search != "" {
		args = append(args, "%"+query.Search+"%")
		conditions = " WHERE (p.sku ILIKE $1 OR p.name ILIKE $1)"
	}

	totalQuery := "SELECT count(*) FROM products p" + conditions

	var total int64
	if err := r.db.GetContext(ctx, &total, totalQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("count products: %w", err)
	}

	listQuery := productSelect + conditions +
		fmt.Sprintf(" ORDER BY p.created_at DESC, p.id DESC LIMIT $%d OFFSET $%d", len(args)+1, len(args)+2)
	args = append(args, query.Limit, (query.Page-1)*query.Limit)

	products := make([]model.Product, 0)
	if err := r.db.SelectContext(ctx, &products, listQuery, args...); err != nil {
		return nil, 0, fmt.Errorf("list products: %w", err)
	}

	return products, total, nil
}

func (r *productRepository) FindByID(ctx context.Context, id int) (*model.Product, error) {
	var product model.Product
	err := r.db.GetContext(ctx, &product, productSelect+" WHERE p.id = $1", id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, constant.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find product by id: %w", err)
	}

	return &product, nil
}

func (r *productRepository) FindBySKU(ctx context.Context, sku string) (*model.Product, error) {
	var product model.Product
	err := r.db.GetContext(ctx, &product, productSelect+" WHERE lower(p.sku) = lower($1)", sku)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, constant.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find product by sku: %w", err)
	}

	return &product, nil
}

func (r *productRepository) Create(ctx context.Context, input model.CreateProductInput) (*model.Product, error) {
	stock := stockOrZero(input.Stock)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin create product tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var id int
	err = tx.GetContext(ctx, &id, `
		INSERT INTO products (sku, name, price, stock, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		input.SKU, input.Name, *input.Price, stock, activeOrTrue(input.IsActive),
	)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == constant.CodeUniqueViolation {
			return nil, constant.ErrDuplicateSKU{SKU: input.SKU}
		}
		return nil, fmt.Errorf("create product: %w", err)
	}

	if stock > 0 {
		note := "Initial stock"
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO stock_movements (product_id, type, qty, note)
			VALUES ($1, $2, $3, $4)`,
			id, constant.MovementTypeIn, stock, note,
		); err != nil {
			return nil, fmt.Errorf("write initial stock movement: %w", err)
		}
	}

	var product model.Product
	if err := tx.GetContext(ctx, &product, productSelect+" WHERE p.id = $1", id); err != nil {
		return nil, fmt.Errorf("reload created product: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit create product tx: %w", err)
	}

	return &product, nil
}

func (r *productRepository) Update(ctx context.Context, id int, input model.UpdateProductInput) (*model.Product, error) {
	setClauses := make([]string, 0, 4)
	args := make([]any, 0, 5)

	if input.SKU != nil {
		args = append(args, *input.SKU)
		setClauses = append(setClauses, fmt.Sprintf("sku = $%d", len(args)))
	}
	if input.Name != nil {
		args = append(args, *input.Name)
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", len(args)))
	}
	if input.Price != nil {
		args = append(args, *input.Price)
		setClauses = append(setClauses, fmt.Sprintf("price = $%d", len(args)))
	}
	if input.IsActive != nil {
		args = append(args, *input.IsActive)
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", len(args)))
	}

	if len(setClauses) == 0 {
		return r.FindByID(ctx, id)
	}

	args = append(args, id)
	query := fmt.Sprintf("UPDATE products SET %s WHERE id = $%d", strings.Join(setClauses, ", "), len(args))

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) {
			switch pqErr.Code {
			case constant.CodeUniqueViolation:
				return nil, constant.ErrDuplicateSKU{SKU: derefString(input.SKU)}
			case constant.CodeForeignKeyViolation:
				return nil, constant.ErrProductHasHistory
			}
		}
		return nil, fmt.Errorf("update product: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("update product rows affected: %w", err)
	}
	if affected == 0 {
		return nil, constant.ErrProductNotFound
	}

	return r.FindByID(ctx, id)
}

func (r *productRepository) Delete(ctx context.Context, id int) error {
	var hasMovements bool
	if err := r.db.GetContext(ctx, &hasMovements,
		"SELECT EXISTS (SELECT 1 FROM stock_movements WHERE product_id = $1)", id,
	); err != nil {
		return fmt.Errorf("check product movements: %w", err)
	}
	if hasMovements {
		return constant.ErrProductHasHistory
	}

	result, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == constant.CodeForeignKeyViolation {
			return constant.ErrProductHasHistory
		}
		return fmt.Errorf("delete product: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete product rows affected: %w", err)
	}
	if affected == 0 {
		return constant.ErrProductNotFound
	}

	return nil
}

func (r *productRepository) ListMovements(ctx context.Context, productID int) ([]model.StockMovement, error) {
	movements := make([]model.StockMovement, 0)
	err := r.db.SelectContext(ctx, &movements, `
		SELECT id, product_id, type, qty, note, created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC`, productID)
	if err != nil {
		return nil, fmt.Errorf("list stock movements: %w", err)
	}

	return movements, nil
}

func (r *productRepository) AdjustStock(
	ctx context.Context, productID int, movementType string, qty int, note *string,
) (*model.StockAdjustmentResult, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin adjust stock tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var currentStock int
	err = tx.GetContext(ctx, &currentStock,
		"SELECT stock FROM products WHERE id = $1 FOR UPDATE", productID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, constant.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock product for stock adjustment: %w", err)
	}

	delta := qty
	if movementType == constant.MovementTypeOut {
		if currentStock < qty {
			return nil, constant.ErrInsufficientStock{Available: currentStock}
		}
		delta = -qty
	}

	if _, err := tx.ExecContext(ctx,
		"UPDATE products SET stock = stock + $1 WHERE id = $2", delta, productID,
	); err != nil {
		return nil, fmt.Errorf("apply stock delta: %w", err)
	}

	var movement model.StockMovement
	if err := tx.GetContext(ctx, &movement, `
		INSERT INTO stock_movements (product_id, type, qty, note)
		VALUES ($1, $2, $3, $4)
		RETURNING id, product_id, type, qty, note, created_at`,
		productID, movementType, qty, note,
	); err != nil {
		return nil, fmt.Errorf("write stock movement: %w", err)
	}

	product := model.Product{}
	if err := tx.GetContext(ctx, &product, productSelect+" WHERE p.id = $1", productID); err != nil {
		return nil, fmt.Errorf("reload product after adjustment: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit adjust stock tx: %w", err)
	}

	return &model.StockAdjustmentResult{Product: product, Movement: movement}, nil
}

func stockOrZero(stock *int) int {
	if stock == nil {
		return 0
	}
	return *stock
}

func activeOrTrue(isActive *bool) bool {
	if isActive == nil {
		return true
	}
	return *isActive
}

func derefString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
