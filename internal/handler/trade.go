package handler

import (
	"encoding/json"
	"mini-trading-system-go/internal/repository"
	"net/http"
)

type TradeHandler struct {
	tradeRepo *repository.TradeRepository
}

func NewTradeHandler(tradeRepo *repository.TradeRepository) *TradeHandler {
	return &TradeHandler{
		tradeRepo: tradeRepo,
	}
}

func (h *TradeHandler) GetTrades(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(h.tradeRepo.GetAll())
}
