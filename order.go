package main

type Side string

const (
	Buy  Side = "Buy"
	Sell Side = "Sell"
)

type Order struct {
	ID       string
	Side     Side
	Price    float64
	Quantity float64
	Time     int64
}
