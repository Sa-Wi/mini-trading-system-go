package model

import "time"

type Trade struct {
	ID        string
	Stock     string
	Price     float64
	Quantity  int
	Timestamp time.Time
}
