package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	OrderBook := NewOrderBook()
	var wg sync.WaitGroup

	orders := []*Order{
		{ID: "S1", Side: Sell, Price: 100.5, Quantity: 10, Time: time.Now().UnixNano()},
		{ID: "S2", Side: Sell, Price: 100.0, Quantity: 5, Time: time.Now().UnixNano()},
		{ID: "B1", Side: Buy, Price: 99.0, Quantity: 8, Time: time.Now().UnixNano()},
		{ID: "B2", Side: Buy, Price: 100.5, Quantity: 12, Time: time.Now().UnixNano()},
	}

	for _, o := range orders {
		wg.Add(1)
		go func(ord *Order) {
			defer wg.Done()
			OrderBook.ProcessOrder(ord)
		}(o)
	}
	wg.Wait()
	fmt.Println("Done")
}
