package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"stockflow/backend/constant"
	"stockflow/backend/model"
	"stockflow/backend/repository"
)

type IOrderService interface {
	Create(ctx context.Context, input model.CreateOrderInput) (*model.SalesOrder, error)
	List(ctx context.Context, page, limit int) (*model.OrderListResult, error)
	Get(ctx context.Context, id int) (*model.SalesOrder, error)
	Cancel(ctx context.Context, id int) (*model.SalesOrder, error)
}

type orderService struct {
	repo repository.IOrderRepository
}

func NewOrderService(repo repository.IOrderRepository) IOrderService {
	return &orderService{repo: repo}
}

func (s *orderService) Create(ctx context.Context, input model.CreateOrderInput) (*model.SalesOrder, error) {
	customer := strings.TrimSpace(input.Customer)

	fields := map[string]any{}
	if customer == "" {
		fields["customer"] = "customer is required"
	}
	if len(input.Items) == 0 {
		fields["items"] = "at least one item is required"
	}
	if len(fields) > 0 {
		return nil, constant.Validation(fields)
	}

	items := make([]model.CreateOrderItemInput, 0, len(input.Items))
	itemFields := map[string]any{}
	seen := make(map[string]struct{}, len(input.Items))

	for index, item := range input.Items {
		path := fmt.Sprintf("items[%d]", index)
		sku := strings.TrimSpace(item.SKU)

		if sku == "" {
			itemFields[path+".sku"] = "sku is required"
			continue
		}

		key := strings.ToUpper(sku)
		if _, duplicate := seen[key]; duplicate {
			itemFields[path+".sku"] = "duplicate sku: " + sku
			continue
		}
		seen[key] = struct{}{}

		if item.Qty <= 0 {
			itemFields[path+".qty"] = "qty must be a positive integer"
		}

		items = append(items, model.CreateOrderItemInput{SKU: sku, Qty: item.Qty})
	}

	if len(itemFields) > 0 {
		return nil, constant.Validation(itemFields)
	}

	order, err := s.repo.Create(ctx, model.CreateOrderInput{Customer: customer, Items: items})
	if err != nil {
		return nil, mapOrderError(err)
	}

	return order, nil
}

func (s *orderService) List(ctx context.Context, page, limit int) (*model.OrderListResult, error) {
	page, limit = normalizePagination(page, limit)

	orders, total, err := s.repo.List(ctx, model.OrderListQuery{Page: page, Limit: limit})
	if err != nil {
		return nil, mapOrderError(err)
	}

	return &model.OrderListResult{Data: orders, Page: page, Limit: limit, Total: total}, nil
}

func (s *orderService) Get(ctx context.Context, id int) (*model.SalesOrder, error) {
	if id <= 0 {
		return nil, orderNotFound()
	}

	order, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, mapOrderError(err)
	}

	return order, nil
}

func (s *orderService) Cancel(ctx context.Context, id int) (*model.SalesOrder, error) {
	if id <= 0 {
		return nil, orderNotFound()
	}

	order, err := s.repo.Cancel(ctx, id)
	if err != nil {
		return nil, mapOrderError(err)
	}

	return order, nil
}

func orderNotFound() *constant.Error {
	return constant.NotFound(constant.CodeOrderNotFound, "order not found")
}

func mapOrderError(err error) error {
	if err == nil {
		return nil
	}

	var unknownSKU constant.ErrUnknownSKU
	if errors.As(err, &unknownSKU) {
		return constant.Validation(map[string]any{
			"items": "unknown sku: " + strings.Join(unknownSKU.SKUs, ", "),
		})
	}

	var insufficientStock constant.ErrInsufficientStock
	if errors.As(err, &insufficientStock) {
		fields := map[string]any{"available": insufficientStock.Available}
		if insufficientStock.SKU != "" {
			fields["sku"] = insufficientStock.SKU
		}
		return constant.Conflict(constant.CodeInsufficientStock, "").Wrap(fields)
	}

	switch {
	case errors.Is(err, constant.ErrOrderNotFound):
		return orderNotFound()
	case errors.Is(err, constant.ErrOrderCancelled):
		return constant.Conflict(constant.CodeOrderAlreadyCancelled, "")
	default:
		return constant.Internal("")
	}
}
