package service

import (
	"context"
	"errors"
	"strings"

	"stockflow/backend/constant"
	"stockflow/backend/model"
	"stockflow/backend/repository"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
	maxNoteLength    = 255
)

type IProductService interface {
	List(ctx context.Context, search string, page, limit int) (*model.ProductListResult, error)
	Get(ctx context.Context, id int) (*model.Product, error)
	Create(ctx context.Context, input model.CreateProductInput) (*model.Product, error)
	Update(ctx context.Context, id int, input model.UpdateProductInput) (*model.Product, error)
	Delete(ctx context.Context, id int) error
	AdjustStock(ctx context.Context, id int, input model.AdjustStockInput) (*model.StockAdjustmentResult, error)
	ListMovements(ctx context.Context, id int) ([]model.StockMovement, error)
}

type productService struct {
	repo repository.IProductRepository
}

func NewProductService(repo repository.IProductRepository) IProductService {
	return &productService{repo: repo}
}

func (s *productService) List(ctx context.Context, search string, page, limit int) (*model.ProductListResult, error) {
	page, limit = normalizePagination(page, limit)

	products, total, err := s.repo.List(ctx, model.ProductListQuery{
		Search: strings.TrimSpace(search),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		return nil, mapProductError(err)
	}

	return &model.ProductListResult{Data: products, Page: page, Limit: limit, Total: total}, nil
}

func (s *productService) Get(ctx context.Context, id int) (*model.Product, error) {
	if id <= 0 {
		return nil, productNotFound()
	}

	product, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapProductError(err)
	}

	return product, nil
}

func (s *productService) Create(ctx context.Context, input model.CreateProductInput) (*model.Product, error) {
	sku := strings.TrimSpace(input.SKU)
	name := strings.TrimSpace(input.Name)

	fields := map[string]any{}
	if sku == "" {
		fields["sku"] = "sku is required"
	}
	if name == "" {
		fields["name"] = "name is required"
	}
	if input.Price == nil {
		fields["price"] = "price is required"
	} else if *input.Price < 0 {
		fields["price"] = "price must be greater than or equal to 0"
	}
	if input.Stock != nil && *input.Stock < 0 {
		fields["stock"] = "stock must be greater than or equal to 0"
	}
	if len(fields) > 0 {
		return nil, constant.Validation(fields)
	}

	product, err := s.repo.Create(ctx, model.CreateProductInput{
		SKU:      sku,
		Name:     name,
		Price:    input.Price,
		Stock:    input.Stock,
		IsActive: input.IsActive,
	})
	if err != nil {
		return nil, mapProductError(err)
	}

	return product, nil
}

func (s *productService) Update(ctx context.Context, id int, input model.UpdateProductInput) (*model.Product, error) {
	if id <= 0 {
		return nil, productNotFound()
	}
	if !input.HasChanges() {
		return nil, constant.Validation(map[string]any{"body": "at least one field must be provided"})
	}

	fields := map[string]any{}
	if input.SKU != nil {
		sku := strings.TrimSpace(*input.SKU)
		if sku == "" {
			fields["sku"] = "sku cannot be empty"
		} else {
			input.SKU = &sku
		}
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			fields["name"] = "name cannot be empty"
		} else {
			input.Name = &name
		}
	}
	if input.Price != nil && *input.Price < 0 {
		fields["price"] = "price must be greater than or equal to 0"
	}
	if len(fields) > 0 {
		return nil, constant.Validation(fields)
	}

	product, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, mapProductError(err)
	}

	return product, nil
}

func (s *productService) Delete(ctx context.Context, id int) error {
	if id <= 0 {
		return productNotFound()
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return mapProductError(err)
	}

	return nil
}

func (s *productService) AdjustStock(
	ctx context.Context, id int, input model.AdjustStockInput,
) (*model.StockAdjustmentResult, error) {
	if id <= 0 {
		return nil, productNotFound()
	}

	fields := map[string]any{}
	movementType := strings.ToLower(strings.TrimSpace(input.Type))
	if movementType != constant.MovementTypeIn && movementType != constant.MovementTypeOut {
		fields["type"] = "type must be either 'in' or 'out'"
	}
	if input.Qty <= 0 {
		fields["qty"] = "qty must be a positive integer"
	}
	note := strings.TrimSpace(input.Note)
	if len(note) > maxNoteLength {
		fields["note"] = "note must be at most 255 characters"
	}
	if len(fields) > 0 {
		return nil, constant.Validation(fields)
	}

	var notePtr *string
	if note != "" {
		notePtr = &note
	}

	result, err := s.repo.AdjustStock(ctx, id, movementType, input.Qty, notePtr)
	if err != nil {
		return nil, mapProductError(err)
	}

	return result, nil
}

func (s *productService) ListMovements(ctx context.Context, id int) ([]model.StockMovement, error) {
	if id <= 0 {
		return nil, productNotFound()
	}

	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return nil, mapProductError(err)
	}

	movements, err := s.repo.ListMovements(ctx, id)
	if err != nil {
		return nil, mapProductError(err)
	}

	return movements, nil
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultPageLimit
	}
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	return page, limit
}

func productNotFound() *constant.Error {
	return constant.NotFound(constant.CodeProductNotFound, "product not found")
}

func mapProductError(err error) error {
	if err == nil {
		return nil
	}

	var duplicateSKU constant.ErrDuplicateSKU
	if errors.As(err, &duplicateSKU) {
		return constant.Conflict(constant.CodeDuplicateSKU, "sku already exists: "+duplicateSKU.SKU)
	}

	var insufficientStock constant.ErrInsufficientStock
	if errors.As(err, &insufficientStock) {
		return constant.Conflict(constant.CodeInsufficientStock, "").
			Wrap(map[string]any{"available": insufficientStock.Available})
	}

	switch {
	case errors.Is(err, constant.ErrProductNotFound):
		return productNotFound()
	case errors.Is(err, constant.ErrProductHasHistory):
		return constant.Conflict(constant.CodeProductHasHistory, "")
	default:
		return constant.Internal("")
	}
}
