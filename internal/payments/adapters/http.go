package adapters

import (
	"hw-4/internal/payments/usecases"
	"net/http"
)

type PaymentHTTPHandler struct {
	app *usecases.App
}

func NewPaymentHTTPHandler(app *usecases.App) *PaymentHTTPHandler {
	return &PaymentHTTPHandler{app: app}
}

func (h *PaymentHTTPHandler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /accounts", h.CreateAccount)
	mux.HandleFunc("POST /accounts/top-up", h.TopUpAccount)
	mux.HandleFunc("GET /accounts/balance", h.ViewBalance)

	return mux
}

func (h *PaymentHTTPHandler) ViewBalance(
	w http.ResponseWriter,
	r *http.Request,
) {

}

func (h *PaymentHTTPHandler) TopUpAccount(
	w http.ResponseWriter,
	r *http.Request,
) {

}

func (h *PaymentHTTPHandler) CreateAccount(
	w http.ResponseWriter,
	r *http.Request,
) {

}
