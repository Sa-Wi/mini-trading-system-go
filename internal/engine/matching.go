package engine

import (
	"fmt"
	"mini-trading-system-go/internal/model"
	"time"

	"github.com/google/uuid"
)

func Matching(orderCh chan model.Order, tradeCh chan model.Trade) {
	pendingOrders := []model.Order{}

	for order := range orderCh {
		if order.Side == "BUY" {
			pendingOrders = append(pendingOrders, order)
		} else if order.Side == "SELL" {
			for i, pendingOrder := range pendingOrders {
				if pendingOrder.Stock == order.Stock && pendingOrder.Price >= order.Price {
					fmt.Println("Trade Terjadi")
					trade := model.Trade{
						ID:        uuid.NewString(),
						Stock:     order.Stock,
						Price:     order.Price,
						Quantity:  order.Quantity,
						Timestamp: time.Now(),
					}

					tradeCh <- trade

					pendingOrders = append(pendingOrders[:i], pendingOrders[i+1:]...)
					break
				}
			}
		}
	}
}
