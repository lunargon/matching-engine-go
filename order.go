package matching_engine_go

type Side string

const (
	Buy  Side = "Buy"
	Sell Side = "Sell"
)

type Order struct {
	ID      string
	Side    Side
	Price   float64
	Quatity float64
	Time    int64
}
