package main

import (
	"container/heap"
	"fmt"
	"sync"
)

type OrderBook struct {
	mu   *sync.Mutex
	bids *BuyHeap
	asks *SellHeap
}

func NewOrderBook() *OrderBook {
	bids := &BuyHeap{}
	asks := &SellHeap{}

	heap.Init(bids)
	heap.Init(asks)

	return &OrderBook{
		mu:   &sync.Mutex{},
		bids: bids,
		asks: asks,
	}
}

func (ob *OrderBook) ProcessOrder(order *Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	if order.Side == Buy {
		ob.matchBuyOrder(order)
	} else {
		ob.matchSellOrder(order)
	}
}

func (ob *OrderBook) matchBuyOrder(order *Order) {
	// matching order when quantity > 0 and asks > 0
	for order.Quantity > 0 && ob.asks.Len() > 0 {
		// Match order when Buy > 0 and match with Sell order
		bestAsk := (*ob.asks)[0] // Peek cheapest order

		// If sell price < cheapest order -> not match
		if order.Price < bestAsk.Price {
			break
		}

		// Matching order
		tradeQty := min(order.Quantity, bestAsk.Quantity)
		order.Quantity -= tradeQty
		bestAsk.Quantity -= tradeQty

		fmt.Printf("[Matching Order] Buy %s & Sell %s | Price: %.4f | Quantity: %.4f \n", order.ID, bestAsk.ID, bestAsk.Price, tradeQty)

		// If asks is run out -> pop from heap
		if bestAsk.Quantity == 0 {
			heap.Pop(ob.asks)
		}
	}
	// If still have buy quantity -> push to heap
	if order.Quantity > 0 {
		heap.Push(ob.bids, order)
		fmt.Printf("[Waiting Order] Buy order %s add to Orderbook (remaining: %.4f) \n", order.ID, order.Quantity)
	}
}

func (ob *OrderBook) matchSellOrder(order *Order) {
	// matching order when quantity > 0 and bids > 0
	for order.Quantity > 0 && ob.bids.Len() > 0 {
		bestBid := (*ob.bids)[0] // Peek highest bid order

		// If sell price > expensive order -> Not match
		if order.Price > bestBid.Price {
			break
		}

		// Match order
		tradeQty := min(order.Quantity, bestBid.Quantity)
		order.Quantity -= tradeQty
		bestBid.Quantity -= tradeQty

		fmt.Printf("[Matching Order] Sell %s & Buy %s | Price: %.4f | Quantity: %.4f \n", order.ID, bestBid.ID, bestBid.Price, tradeQty)

		if bestBid.Quantity == 0 {
			heap.Pop(ob.bids)
		}
	}
	if order.Quantity > 0 {
		heap.Push(ob.asks, order)
		fmt.Printf("[Waiting Order] Sell order %s add to Orderbook (remaining: %.4f) \n", order.ID, order.Quantity)
	}
}
