package model

type Order struct {
	Stock    string
	Side     string // BUY / SELL
	Price    float64
	Quantity int
}
