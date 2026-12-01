package main

import (
	"fmt"
	"time"
)

func main() {
	orderBook := NewOrderBook()

	now := time.Now().UnixNano()
	orders := []*Order{
		{ID: "S1", Side: Sell, Price: 100.5, Quantity: 10, Time: now},
		{ID: "S2", Side: Sell, Price: 100.0, Quantity: 5, Time: now + 1},
		{ID: "B1", Side: Buy, Price: 99.0, Quantity: 8, Time: now + 2},
		{ID: "B2", Side: Buy, Price: 100.5, Quantity: 12, Time: now + 3},
	}

	for _, o := range orders {
		orderBook.ProcessOrder(o)
	}

	fmt.Println("Done")
}
