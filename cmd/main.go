package main

import (
	"belajar-goroutine/internal/engine"
	"belajar-goroutine/internal/handler"
	"belajar-goroutine/internal/model"
	"belajar-goroutine/internal/repository"
	"fmt"
	"net/http"
)

func main() {
	orderCh := make(chan model.Order)
	tradeCh := make(chan model.Trade)

	orderRepo := repository.NewOrderRepository()
	tradeRepo := repository.NewTradeRepository()

	orderHandler := handler.NewOrderHandler(orderCh, orderRepo)
	tradeHandler := handler.NewTradeHandler(tradeRepo)

	// Routes
	http.HandleFunc("/order", orderHandler.CreateOrder)
	http.HandleFunc("/orders", orderHandler.GetOrders)
	http.HandleFunc("/trades", tradeHandler.GetTrades)

	// Start goroutine
	go tradeRepo.ListenAndSave(tradeCh)
	go engine.Matching(orderCh, tradeCh)

	fmt.Println("Server jalan di :8080")
	http.ListenAndServe(":8080", nil)
}
