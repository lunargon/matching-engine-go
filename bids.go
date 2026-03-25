package matching_engine_go

type BuyHeap []*Order

func (bh BuyHeap) Len() int {
	return len(bh)
}

func (bh BuyHeap) Swap(i, j int) {
	bh[i], bh[j] = bh[j], bh[i]
}

func (bh BuyHeap) Less(i, j int) bool {
	if bh[i].Price == bh[j].Price {
		return bh[i].Time < bh[j].Time // Priority by time
	}

	return bh[i].Price > bh[j].Price // Priority high price
}

func (bh *BuyHeap) Push(ord any) {
	*bh = append(*bh, ord.(*Order))
}

func (bh *BuyHeap) Pop() any {
	old := *bh

	n := len(old)
	item := old[n-1]
	*bh = old[:n-1]

	return item
}
