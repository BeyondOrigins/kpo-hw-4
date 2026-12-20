package tests

import (
	"context"
	"errors"
	orderAdapters "hw-4/internal/orders/adapters"
	orderEntities "hw-4/internal/orders/entities"
	orderPorts "hw-4/internal/orders/ports"
	orderUsecases "hw-4/internal/orders/usecases"
	paymentAdapters "hw-4/internal/payments/adapters"
	paymentEntities "hw-4/internal/payments/entities"
	paymentPorts "hw-4/internal/payments/ports"
	paymentUsecases "hw-4/internal/payments/usecases"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var errStorageUnavailable = errors.New("storage unavailable")

type failedPaymentRepository struct {
	paymentPorts.PaymentRepository
}

func (failedPaymentRepository) AddAccount(context.Context, paymentEntities.Account) error {
	return errStorageUnavailable
}

func (failedPaymentRepository) TopUpAccount(context.Context, string, paymentEntities.Money) error {
	return errStorageUnavailable
}

func (failedPaymentRepository) GetAccountBalance(context.Context, string) (paymentEntities.Money, error) {
	return 0, errStorageUnavailable
}

type failedOrderRepository struct {
	orderPorts.OrderRepository
}

func (failedOrderRepository) GetOrders(context.Context, string) ([]orderEntities.Order, error) {
	return nil, errStorageUnavailable
}

func (failedOrderRepository) GetOrderStatus(context.Context, string, string) (orderEntities.OrderStatus, error) {
	return "", errStorageUnavailable
}

type failedOrderUnitOfWork struct{}

func (failedOrderUnitOfWork) Run(context.Context, func(orderPorts.OrderTransaction) error) error {
	return errStorageUnavailable
}

func TestInternalErrors(t *testing.T) {
	paymentApp := paymentUsecases.NewApp(failedPaymentRepository{}, nil, nil, nil, nil)
	orderApp := orderUsecases.NewApp(failedOrderRepository{}, nil, nil, failedOrderUnitOfWork{})
	payments := paymentAdapters.NewPaymentHTTPHandler(paymentApp).Routes()
	orders := orderAdapters.NewOrderHTTPHandler(orderApp).Routes()

	for _, tc := range []struct {
		handler            http.Handler
		method, path, body string
	}{
		{payments, "POST", "/accounts", ""},
		{payments, "POST", "/accounts/top-up", `{"amount":1}`},
		{payments, "GET", "/accounts/balance", ""},
		{orders, "POST", "/orders", `{"amount":1}`},
		{orders, "GET", "/orders", ""},
		{orders, "GET", "/orders/test/status", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("X-User-ID", "test-user")
			rec := httptest.NewRecorder()
			tc.handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError || strings.TrimSpace(rec.Body.String()) != "Internal server error" {
				t.Fatalf("expected 500, got %d: %s", rec.Code, rec.Body)
			}
		})
	}
}
