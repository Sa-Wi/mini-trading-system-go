package repository

import (
	"mini-trading-system-go/internal/model"
	"sync"
)

type OrderRepository struct {
	mu     sync.Mutex
	orders []model.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		mu:     sync.Mutex{},
		orders: []model.Order{},
	}
}

func (r *OrderRepository) Save(order model.Order) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.orders = append(r.orders, order)
}

func (r *OrderRepository) GetAll() []model.Order {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.orders
}
