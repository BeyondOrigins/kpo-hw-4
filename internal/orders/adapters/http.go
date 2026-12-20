package adapters

import (
	"encoding/json"
	"errors"
	"hw-4/internal/orders/entities"
	"hw-4/internal/orders/ports"
	"hw-4/internal/orders/usecases"
	"io"
	"log"
	"net/http"
	"strings"
)

type OrderHTTPHandler struct {
	app *usecases.App
}

type orderResponse struct {
	ID          string               `json:"id"`
	UserID      string               `json:"user_id"`
	Amount      entities.Money       `json:"amount"`
	Description string               `json:"description"`
	Status      entities.OrderStatus `json:"status"`
}

func NewOrderHTTPHandler(app *usecases.App) *OrderHTTPHandler {
	return &OrderHTTPHandler{app: app}
}

func (h *OrderHTTPHandler) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders", h.CreateOrder)
	mux.HandleFunc("GET /orders", h.GetOrders)
	mux.HandleFunc("GET /orders/{orderID}/status", h.ViewStatus)

	return mux
}

func (h *OrderHTTPHandler) CreateOrder(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := orderUserID(w, r)
	if !ok {
		return
	}

	var request struct {
		Amount      *entities.Money `json:"amount"`
		Description string          `json:"description"`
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

	order, err := h.app.CreateOrder(r.Context(), userID, *request.Amount, request.Description)
	if err != nil {
		writeOrderHTTPError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", "/orders/"+order.GetID()+"/status")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(toOrderResponse(*order)); err != nil {
		log.Printf("encode order response: %v", err)
	}
}

func (h *OrderHTTPHandler) GetOrders(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := orderUserID(w, r)
	if !ok {
		return
	}

	orders, err := h.app.GetOrders(r.Context(), userID)
	if err != nil {
		writeOrderHTTPError(w, err)
		return
	}

	response := make([]orderResponse, 0, len(orders))
	for _, order := range orders {
		response = append(response, toOrderResponse(order))
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("encode orders response: %v", err)
	}
}

func (h *OrderHTTPHandler) ViewStatus(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, ok := orderUserID(w, r)
	if !ok {
		return
	}

	status, err := h.app.ViewStatus(r.Context(), userID, r.PathValue("orderID"))
	if err != nil {
		writeOrderHTTPError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"status": status,
	}); err != nil {
		log.Printf("encode order status response: %v", err)
	}
}

func toOrderResponse(order entities.Order) orderResponse {
	return orderResponse{
		ID:          order.GetID(),
		UserID:      order.GetUserID(),
		Amount:      order.GetAmount(),
		Description: order.GetDescription(),
		Status:      order.GetStatus(),
	}
}

func orderUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := strings.TrimSpace(r.Header.Get("X-User-ID"))
	if userID == "" {
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return "", false
	}
	return userID, true
}

func writeOrderHTTPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ports.ErrOrderNotFound):
		http.Error(w, "Order not found", http.StatusNotFound)
	case errors.Is(err, entities.ErrNegMoneyAmount):
		http.Error(w, entities.ErrNegMoneyAmount.Error(), http.StatusBadRequest)
	default:
		log.Printf("order request failed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
