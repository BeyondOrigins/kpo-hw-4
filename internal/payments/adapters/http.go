package adapters

import (
	"encoding/json"
	"errors"
	"hw-4/internal/payments/entities"
	"hw-4/internal/payments/ports"
	"hw-4/internal/payments/usecases"
	"io"
	"log"
	"net/http"
	"strings"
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
	userID, ok := paymentUserID(w, r)
	if !ok {
		return
	}

	balance, err := h.app.ViewBalance(r.Context(), userID)
	if err != nil {
		writePaymentHTTPError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"balance": balance,
	}); err != nil {
		log.Printf("encode balance response: %v", err)
	}
}

func (h *PaymentHTTPHandler) TopUpAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := paymentUserID(w, r)
	if !ok {
		return
	}

	var request struct {
		Amount *entities.Money `json:"amount"`
	}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&request); err != nil || request.Amount == nil {
		http.Error(w, "A valid amount is required", http.StatusBadRequest)
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if err := h.app.TopUpAccount(r.Context(), userID, *request.Amount); err != nil {
		writePaymentHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PaymentHTTPHandler) CreateAccount(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := paymentUserID(w, r)
	if !ok {
		return
	}

	if err := h.app.CreateAccount(r.Context(), userID); err != nil {
		writePaymentHTTPError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func paymentUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if userID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return "", false
	}
	return userID, true
}

func writePaymentHTTPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ports.ErrAccountNotFound):
		http.Error(w, "Account not found", http.StatusNotFound)
	case errors.Is(err, ports.ErrAccountAlreadyExists):
		http.Error(w, "Account already exists", http.StatusConflict)
	case errors.Is(err, entities.ErrNegMoneyAmount):
		http.Error(w, entities.ErrNegMoneyAmount.Error(), http.StatusBadRequest)
	case errors.Is(err, entities.ErrBalanceOverflow):
		http.Error(w, entities.ErrBalanceOverflow.Error(), http.StatusBadRequest)
	default:
		log.Printf("payment request failed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
