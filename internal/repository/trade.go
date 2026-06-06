package repository

import (
	"mini-trading-system-go/internal/model"
	"sync"
)

type TradeRepository struct {
	mu     sync.Mutex
	trades []model.Trade
}

func NewTradeRepository() *TradeRepository {
	return &TradeRepository{
		mu:     sync.Mutex{},
		trades: []model.Trade{},
	}
}

func (r *TradeRepository) Save(trade model.Trade) {
	r.trades = append(r.trades, trade)
}

func (r *TradeRepository) GetAll() []model.Trade {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.trades
}

func (r *TradeRepository) ListenAndSave(tradeCh chan model.Trade) {
	for trade := range tradeCh {
		r.mu.Lock()
		r.Save(trade)
		r.mu.Unlock()
	}
}
