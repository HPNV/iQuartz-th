package service

import (
	"context"
	"errors"
	"testing"

	"stockflow/backend/constant"
	"stockflow/backend/model"
)

type stubOrderRepository struct {
	createdInput *model.CreateOrderInput
	createResult *model.SalesOrder
	createErr    error
	findResult   *model.SalesOrder
	findErr      error
	cancelResult *model.SalesOrder
	cancelErr    error
}

func (s *stubOrderRepository) Create(
	_ context.Context, input model.CreateOrderInput,
) (*model.SalesOrder, error) {
	s.createdInput = &input
	if s.createErr != nil {
		return nil, s.createErr
	}
	if s.createResult != nil {
		return s.createResult, nil
	}

	return &model.SalesOrder{ID: 1, Customer: input.Customer, Status: constant.OrderStatusCreated}, nil
}

func (s *stubOrderRepository) List(
	_ context.Context, _ model.OrderListQuery,
) ([]model.SalesOrder, int64, error) {
	return nil, 0, nil
}

func (s *stubOrderRepository) FindByID(_ context.Context, _ int) (*model.SalesOrder, error) {
	if s.findErr != nil {
		return nil, s.findErr
	}

	return s.findResult, nil
}

func (s *stubOrderRepository) Cancel(_ context.Context, _ int) (*model.SalesOrder, error) {
	if s.cancelErr != nil {
		return nil, s.cancelErr
	}

	return s.cancelResult, nil
}

func assertAppError(t *testing.T, err error, status int, code string) *constant.Error {
	t.Helper()

	var appErr *constant.Error
	if !errors.As(err, &appErr) {
		t.Fatalf("expected a *constant.Error, got %v", err)
	}
	if appErr.Status != status {
		t.Errorf("status is %d, want %d", appErr.Status, status)
	}
	if appErr.Code != code {
		t.Errorf("code is %q, want %q", appErr.Code, code)
	}

	return appErr
}

func TestOrderCreateRejectsInvalidDraftsBeforeTouchingTheRepository(t *testing.T) {
	testCases := []struct {
		name      string
		customer  string
		items     []model.CreateOrderItemInput
		wantField string
	}{
		{
			name:      "missing customer",
			customer:  "   ",
			items:     []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 1}},
			wantField: "customer",
		},
		{
			name:      "no items",
			customer:  "Budi",
			items:     nil,
			wantField: "items",
		},
		{
			name:      "quantity not positive",
			customer:  "Budi",
			items:     []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 0}},
			wantField: "items[0].qty",
		},
		{
			name:      "duplicate sku",
			customer:  "Budi",
			items:     []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 1}, {SKU: "SF-001", Qty: 2}},
			wantField: "items[1].sku",
		},
		{
			name:      "empty sku",
			customer:  "Budi",
			items:     []model.CreateOrderItemInput{{SKU: "  ", Qty: 1}},
			wantField: "items[0].sku",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repo := &stubOrderRepository{}
			svc := NewOrderService(repo)

			_, err := svc.Create(context.Background(), model.CreateOrderInput{
				Customer: testCase.customer,
				Items:    testCase.items,
			})

			appErr := assertAppError(t, err, 400, constant.CodeValidation)
			if _, found := appErr.Fields[testCase.wantField]; !found {
				t.Errorf("expected a %q field message, got %v", testCase.wantField, appErr.Fields)
			}
			if repo.createdInput != nil {
				t.Error("the repository must not be called for an invalid draft")
			}
		})
	}
}

func TestOrderCreateTrimsInputBeforeSaving(t *testing.T) {
	repo := &stubOrderRepository{}
	svc := NewOrderService(repo)

	if _, err := svc.Create(context.Background(), model.CreateOrderInput{
		Customer: "  Budi Santoso  ",
		Items:    []model.CreateOrderItemInput{{SKU: "  SF-001 ", Qty: 2}},
	}); err != nil {
		t.Fatalf("create order: %v", err)
	}

	if repo.createdInput == nil {
		t.Fatal("expected the repository to be called")
	}
	if repo.createdInput.Customer != "Budi Santoso" {
		t.Errorf("customer is %q, want %q", repo.createdInput.Customer, "Budi Santoso")
	}
	if repo.createdInput.Items[0].SKU != "SF-001" {
		t.Errorf("sku is %q, want %q", repo.createdInput.Items[0].SKU, "SF-001")
	}
}

func TestOrderCreateMapsInsufficientStock(t *testing.T) {
	repo := &stubOrderRepository{
		createErr: constant.ErrInsufficientStock{SKU: "SF-001", Available: 2},
	}
	svc := NewOrderService(repo)

	_, err := svc.Create(context.Background(), model.CreateOrderInput{
		Customer: "Budi",
		Items:    []model.CreateOrderItemInput{{SKU: "SF-001", Qty: 5}},
	})

	appErr := assertAppError(t, err, 409, constant.CodeInsufficientStock)
	if appErr.Fields["sku"] != "SF-001" {
		t.Errorf("sku field is %v, want SF-001", appErr.Fields["sku"])
	}
	if appErr.Fields["available"] != 2 {
		t.Errorf("available field is %v, want 2", appErr.Fields["available"])
	}
}

func TestOrderCreateMapsUnknownSKU(t *testing.T) {
	repo := &stubOrderRepository{createErr: constant.ErrUnknownSKU{SKUs: []string{"SF-404"}}}
	svc := NewOrderService(repo)

	_, err := svc.Create(context.Background(), model.CreateOrderInput{
		Customer: "Budi",
		Items:    []model.CreateOrderItemInput{{SKU: "SF-404", Qty: 1}},
	})

	assertAppError(t, err, 400, constant.CodeValidation)
}

func TestOrderGetAndCancelMapDomainErrors(t *testing.T) {
	t.Run("missing order", func(t *testing.T) {
		svc := NewOrderService(&stubOrderRepository{findErr: constant.ErrOrderNotFound})

		_, err := svc.Get(context.Background(), 99)
		assertAppError(t, err, 404, constant.CodeOrderNotFound)
	})

	t.Run("already cancelled", func(t *testing.T) {
		svc := NewOrderService(&stubOrderRepository{cancelErr: constant.ErrOrderCancelled})

		_, err := svc.Cancel(context.Background(), 1)
		assertAppError(t, err, 409, constant.CodeOrderAlreadyCancelled)
	})
}
