package matching

import "time"

// Side is buy or sell.
type Side int

const (
	SideUnspecified Side = iota
	SideBuy
	SideSell
)

// OrderType is limit or market.
type OrderType int

const (
	TypeUnspecified OrderType = iota
	TypeLimit
	TypeMarket
)

// Status of an order in the engine.
type Status int

const (
	StatusUnspecified Status = iota
	StatusPending
	StatusPartiallyFilled
	StatusFilled
	StatusCancelled
	StatusRejected
)

// Order is the domain order used inside the matching engine.
type Order struct {
	OrderID        string
	UserID         string
	Symbol         string
	Side           Side
	Type           OrderType
	Quantity       float64
	Price          float64
	Status         Status
	FilledQuantity float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	seq            int64 // insertion order for price-time priority
}

// RemainingQuantity returns quantity not yet filled.
func (o *Order) RemainingQuantity() float64 {
	q := o.Quantity - o.FilledQuantity
	if q < 0 {
		return 0
	}
	return q
}

// Trade represents a single fill between two orders.
type Trade struct {
	TradeID      string
	Symbol       string
	BuyOrderID   string
	SellOrderID  string
	BuyerUserID  string
	SellerUserID string
	Quantity     float64
	Price        float64
	Timestamp    time.Time
}

// MatchResult is returned by the engine for a submitted order.
type MatchResult struct {
	Order    Order
	Fills    []Trade
	Accepted bool
	Reject   string
}
