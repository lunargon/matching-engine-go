package matching_engine_go

type SellHeap []*Order

func (sh SellHeap) Len() int {
	return len(sh)
}
func (sh SellHeap) Swap(i, j int) {
	sh[i], sh[j] = sh[j], sh[i]
}

func (sh SellHeap) Less(i, j int) bool {
	if sh[i].Price == sh[j].Price {
		return sh[i].Time < sh[j].Time // Priority by time
	}
	return sh[i].Price < sh[j].Price // Priority low price
}

func (sh *SellHeap) Push(ord any) {
	*sh = append(*sh, ord.(*Order))
}

func (sh *SellHeap) Pop() any {
	old := *sh

	n := len(old)
	item := old[n-1]
	*sh = old[:n-1]

	return item
}
