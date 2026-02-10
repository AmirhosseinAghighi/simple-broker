package matching

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Engine implements Price-Time priority matching.
// Bids: sorted by price desc, then by time asc (FIFO at same price).
// Asks: sorted by price asc, then by time asc.
type Engine struct {
	mu       sync.RWMutex
	books    map[string]*OrderBook
	seq      int64
	orderSeq map[string]int64 // orderID -> sequence for priority
}

// OrderBook holds bids and asks for one symbol.
type OrderBook struct {
	Symbol string
	Bids   []*Order // price desc, then seq asc
	Asks   []*Order // price asc, then seq asc
}

// NewEngine creates a new matching engine.
func NewEngine() *Engine {
	return &Engine{
		books:    make(map[string]*OrderBook),
		orderSeq: make(map[string]int64),
	}
}

// book returns or creates the order book for the symbol.
func (e *Engine) book(symbol string) *OrderBook {
	if e.books[symbol] == nil {
		e.books[symbol] = &OrderBook{Symbol: symbol}
	}
	return e.books[symbol]
}

// Submit adds an order and runs matching. Returns the order (possibly filled/partial) and any fills.
func (e *Engine) Submit(o Order) MatchResult {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Reject invalid
	if o.Symbol == "" || o.OrderID == "" || o.UserID == "" {
		return MatchResult{Order: o, Accepted: false, Reject: "missing symbol, order_id, or user_id"}
	}
	if o.Quantity <= 0 {
		return MatchResult{Order: o, Accepted: false, Reject: "quantity must be positive"}
	}
	if o.Type == TypeLimit && o.Price <= 0 {
		return MatchResult{Order: o, Accepted: false, Reject: "limit order requires positive price"}
	}
	if o.Type == TypeMarket && o.Side == SideBuy {
		// Market buy: we need at least one ask; use 0 as "take best"
		o.Price = 0
	}
	if o.Type == TypeMarket && o.Side == SideSell {
		o.Price = 0 // will match against best bid; we use max float for "sell at any bid" in compares
	}

	e.seq++
	o.seq = e.seq
	e.orderSeq[o.OrderID] = o.seq
	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	o.Status = StatusPending
	o.FilledQuantity = 0

	book := e.book(o.Symbol)
	var fills []Trade

	if o.Side == SideBuy {
		fills = e.matchBuy(book, &o)
	} else {
		fills = e.matchSell(book, &o)
	}

	// If remaining quantity, add to book (limit only; market would be rejected if no match)
	if o.Type == TypeLimit && o.RemainingQuantity() > 0 {
		e.addToBook(book, &o)
	}
	if o.Type == TypeMarket && o.RemainingQuantity() > 0 {
		// Unfilled market order: reject or cancel remainder (we treat as reject for simplicity)
		e.removeFromBook(book, &o)
		o.Status = StatusRejected
		o.UpdatedAt = time.Now().UTC()
		return MatchResult{Order: o, Fills: fills, Accepted: true, Reject: "market order partially filled; remainder rejected"}
	}

	e.updateOrderStatus(&o)
	o.UpdatedAt = time.Now().UTC()
	return MatchResult{Order: o, Fills: fills, Accepted: true}
}

func (e *Engine) updateOrderStatus(o *Order) {
	if o.FilledQuantity >= o.Quantity {
		o.Status = StatusFilled
	} else if o.FilledQuantity > 0 {
		o.Status = StatusPartiallyFilled
	} else if o.Status != StatusRejected && o.Status != StatusCancelled {
		o.Status = StatusPending
	}
}

// matchBuy matches a buy order against the ask side (lowest ask first, then FIFO).
func (e *Engine) matchBuy(book *OrderBook, o *Order) []Trade {
	var fills []Trade
	for len(book.Asks) > 0 && o.RemainingQuantity() > 0 {
		best := book.Asks[0]
		// Limit buy: only match if ask price <= our price. Market buy: match any.
		matchPrice := best.Price
		if o.Type == TypeLimit && o.Price < matchPrice {
			break
		}
		qty := o.RemainingQuantity()
		if qty > best.RemainingQuantity() {
			qty = best.RemainingQuantity()
		}
		if qty <= 0 {
			e.removeFromBook(book, best)
			continue
		}
		// Fill at resting order's price (price-time: we take their price).
		trade := Trade{
			TradeID:      uuid.New().String(),
			Symbol:       o.Symbol,
			BuyOrderID:   o.OrderID,
			SellOrderID:  best.OrderID,
			BuyerUserID:  o.UserID,
			SellerUserID: best.UserID,
			Quantity:     qty,
			Price:        matchPrice,
			Timestamp:    time.Now().UTC(),
		}
		fills = append(fills, trade)
		o.FilledQuantity += qty
		best.FilledQuantity += qty
		if best.RemainingQuantity() <= 0 {
			e.removeFromBook(book, best)
			best.Status = StatusFilled
			best.UpdatedAt = time.Now().UTC()
		} else {
			best.Status = StatusPartiallyFilled
			best.UpdatedAt = time.Now().UTC()
		}
	}
	return fills
}

// matchSell matches a sell order against the bid side (highest bid first, then FIFO).
func (e *Engine) matchSell(book *OrderBook, o *Order) []Trade {
	var fills []Trade
	for len(book.Bids) > 0 && o.RemainingQuantity() > 0 {
		best := book.Bids[0]
		// Limit sell: only match if bid price >= our price. Market sell: match any.
		matchPrice := best.Price
		if o.Type == TypeLimit && o.Price > matchPrice {
			break
		}
		qty := o.RemainingQuantity()
		if qty > best.RemainingQuantity() {
			qty = best.RemainingQuantity()
		}
		if qty <= 0 {
			e.removeFromBook(book, best)
			continue
		}
		trade := Trade{
			TradeID:      uuid.New().String(),
			Symbol:       o.Symbol,
			BuyOrderID:   best.OrderID,
			SellOrderID:  o.OrderID,
			BuyerUserID:  best.UserID,
			SellerUserID: o.UserID,
			Quantity:     qty,
			Price:        matchPrice,
			Timestamp:    time.Now().UTC(),
		}
		fills = append(fills, trade)
		o.FilledQuantity += qty
		best.FilledQuantity += qty
		if best.RemainingQuantity() <= 0 {
			e.removeFromBook(book, best)
			best.Status = StatusFilled
			best.UpdatedAt = time.Now().UTC()
		} else {
			best.Status = StatusPartiallyFilled
			best.UpdatedAt = time.Now().UTC()
		}
	}
	return fills
}

func (e *Engine) addToBook(book *OrderBook, o *Order) {
	if o.Side == SideBuy {
		book.Bids = append(book.Bids, o)
		sort.Slice(book.Bids, func(i, j int) bool {
			if book.Bids[i].Price != book.Bids[j].Price {
				return book.Bids[i].Price > book.Bids[j].Price
			}
			return book.Bids[i].seq < book.Bids[j].seq
		})
	} else {
		book.Asks = append(book.Asks, o)
		sort.Slice(book.Asks, func(i, j int) bool {
			if book.Asks[i].Price != book.Asks[j].Price {
				return book.Asks[i].Price < book.Asks[j].Price
			}
			return book.Asks[i].seq < book.Asks[j].seq
		})
	}
}

func (e *Engine) removeFromBook(book *OrderBook, o *Order) {
	if o.Side == SideBuy {
		for i, b := range book.Bids {
			if b.OrderID == o.OrderID {
				book.Bids = append(book.Bids[:i], book.Bids[i+1:]...)
				return
			}
		}
	} else {
		for i, a := range book.Asks {
			if a.OrderID == o.OrderID {
				book.Asks = append(book.Asks[:i], book.Asks[i+1:]...)
				return
			}
		}
	}
}

// Cancel removes an order from the book if it is still resting. Returns true if found and cancelled.
func (e *Engine) Cancel(symbol, orderID string) (bool, *Order) {
	e.mu.Lock()
	defer e.mu.Unlock()
	book := e.book(symbol)
	for _, o := range book.Bids {
		if o.OrderID == orderID {
			e.removeFromBook(book, o)
			o.Status = StatusCancelled
			o.UpdatedAt = time.Now().UTC()
			return true, o
		}
	}
	for _, o := range book.Asks {
		if o.OrderID == orderID {
			e.removeFromBook(book, o)
			o.Status = StatusCancelled
			o.UpdatedAt = time.Now().UTC()
			return true, o
		}
	}
	return false, nil
}

// OrderBookSnapshot returns bids and asks as levels (aggregated by price) and sequence.
func (e *Engine) OrderBookSnapshot(symbol string, depth int) (bids, asks []PriceLevel, seq int64) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	book := e.book(symbol)
	bids = aggregateLevels(book.Bids, depth, true)
	asks = aggregateLevels(book.Asks, depth, false)
	return bids, asks, e.seq
}

// PriceLevel is one level in the book (price + total quantity + count).
type PriceLevel struct {
	Price   float64
	Qty     float64
	NumOrders int
}

func aggregateLevels(orders []*Order, depth int, desc bool) []PriceLevel {
	byPrice := make(map[float64]struct{ qty float64; n int })
	for _, o := range orders {
		q := o.RemainingQuantity()
		if q <= 0 {
			continue
		}
		byPrice[o.Price] = struct{ qty float64; n int }{
			byPrice[o.Price].qty + q,
			byPrice[o.Price].n + 1,
		}
	}
	var levels []PriceLevel
	for p, v := range byPrice {
		levels = append(levels, PriceLevel{Price: p, Qty: v.qty, NumOrders: v.n})
	}
	sort.Slice(levels, func(i, j int) bool {
		if desc {
			return levels[i].Price > levels[j].Price
		}
		return levels[i].Price < levels[j].Price
	})
	if depth > 0 && len(levels) > depth {
		levels = levels[:depth]
	}
	if levels == nil {
		return []PriceLevel{}
	}
	return levels
}

// GetOrder finds a resting order by ID (searches all books). Not efficient for production; used for tests.
func (e *Engine) GetOrder(orderID string) (*Order, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, book := range e.books {
		for _, o := range book.Bids {
			if o.OrderID == orderID {
				return o, nil
			}
		}
		for _, o := range book.Asks {
			if o.OrderID == orderID {
				return o, nil
			}
		}
	}
	return nil, fmt.Errorf("order not found: %s", orderID)
}
