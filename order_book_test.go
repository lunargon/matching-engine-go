package main

import (
	"testing"
	"time"
)

func TestOrderBook_ExactMatch(t *testing.T) {
	ob := NewOrderBook()

	now := time.Now().UnixNano()
	sell := &Order{ID: "S1", Side: Sell, Price: 100.0, Quantity: 10, Time: now}
	buy := &Order{ID: "B1", Side: Buy, Price: 100.0, Quantity: 10, Time: now + 1}

	ob.ProcessOrder(sell)
	if ob.asks.Len() != 1 {
		t.Fatalf("expected 1 ask, got %d", ob.asks.Len())
	}

	ob.ProcessOrder(buy)
	if ob.asks.Len() != 0 {
		t.Errorf("expected 0 asks after full match, got %d", ob.asks.Len())
	}
	if ob.bids.Len() != 0 {
		t.Errorf("expected 0 bids after full match, got %d", ob.bids.Len())
	}
	if buy.Quantity != 0 {
		t.Errorf("expected buy quantity 0, got %f", buy.Quantity)
	}
	if sell.Quantity != 0 {
		t.Errorf("expected sell quantity 0, got %f", sell.Quantity)
	}
}

func TestOrderBook_PartialMatch(t *testing.T) {
	ob := NewOrderBook()

	now := time.Now().UnixNano()
	sell := &Order{ID: "S1", Side: Sell, Price: 100.0, Quantity: 10, Time: now}
	buy := &Order{ID: "B1", Side: Buy, Price: 100.0, Quantity: 6, Time: now + 1}

	ob.ProcessOrder(sell)
	ob.ProcessOrder(buy)

	if ob.asks.Len() != 1 {
		t.Fatalf("expected 1 ask remaining, got %d", ob.asks.Len())
	}
	bestAsk := (*ob.asks)[0]
	if bestAsk.Quantity != 4 {
		t.Errorf("expected remaining ask quantity 4, got %f", bestAsk.Quantity)
	}
	if buy.Quantity != 0 {
		t.Errorf("expected buy order fully filled (0 remaining), got %f", buy.Quantity)
	}
}

func TestOrderBook_NoMatchWhenPricesDoNotCross(t *testing.T) {
	ob := NewOrderBook()

	now := time.Now().UnixNano()
	sell := &Order{ID: "S1", Side: Sell, Price: 105.0, Quantity: 10, Time: now}
	buy := &Order{ID: "B1", Side: Buy, Price: 100.0, Quantity: 5, Time: now + 1}

	ob.ProcessOrder(sell)
	ob.ProcessOrder(buy)

	if ob.asks.Len() != 1 {
		t.Errorf("expected 1 ask in book, got %d", ob.asks.Len())
	}
	if ob.bids.Len() != 1 {
		t.Errorf("expected 1 bid in book, got %d", ob.bids.Len())
	}
}

func TestOrderBook_PriceTimePriority(t *testing.T) {
	ob := NewOrderBook()

	now := time.Now().UnixNano()
	// Two sell orders at different prices
	s1 := &Order{ID: "S1", Side: Sell, Price: 101.0, Quantity: 5, Time: now}
	s2 := &Order{ID: "S2", Side: Sell, Price: 100.0, Quantity: 5, Time: now + 1}

	ob.ProcessOrder(s1)
	ob.ProcessOrder(s2)

	// Buy order that can cover both
	b1 := &Order{ID: "B1", Side: Buy, Price: 102.0, Quantity: 8, Time: now + 2}
	ob.ProcessOrder(b1)

	// S2 (cheaper price 100.0) should be matched completely first (5 units),
	// and S1 (101.0) matched partially (3 units).
	if s2.Quantity != 0 {
		t.Errorf("expected cheaper ask S2 to be fully filled, remaining: %f", s2.Quantity)
	}
	if s1.Quantity != 2 {
		t.Errorf("expected S1 to have 2 remaining, got %f", s1.Quantity)
	}
	if ob.asks.Len() != 1 {
		t.Errorf("expected 1 ask remaining in book, got %d", ob.asks.Len())
	}
}
