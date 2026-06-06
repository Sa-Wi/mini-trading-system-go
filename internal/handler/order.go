package handler

import (
	"encoding/json"
	"mini-trading-system-go/internal/model"
	"mini-trading-system-go/internal/repository"
	"net/http"
)

type OrderHandler struct {
	orderCh   chan<- model.Order
	orderRepo *repository.OrderRepository
}

func NewOrderHandler(orderCh chan<- model.Order, orderRepo *repository.OrderRepository) *OrderHandler {
	return &OrderHandler{
		orderCh:   orderCh,
		orderRepo: orderRepo,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	h.orderRepo.Save(order)
	h.orderCh <- order
	w.WriteHeader(http.StatusCreated)
}

func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(h.orderRepo.GetAll())
}
