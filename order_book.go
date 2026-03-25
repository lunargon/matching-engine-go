package matching_engine_go

import (
	"container/heap"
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

func (ob OrderBook) ProcessOrder(order *Order) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	if order.Side == Buy {

	} else {

	}
}
