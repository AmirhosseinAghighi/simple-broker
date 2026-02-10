package matching

import (
	"testing"
	"time"
)

func order(id, user, symbol string, side Side, orderType OrderType, qty, price float64) Order {
	return Order{
		OrderID:   id,
		UserID:    user,
		Symbol:    symbol,
		Side:      side,
		Type:      orderType,
		Quantity:  qty,
		Price:     price,
		CreatedAt: time.Now().UTC(),
	}
}

// TestRejectInvalidOrder ensures invalid orders are rejected (no match, no book entry).
func TestRejectInvalidOrder(t *testing.T) {
	eng := NewEngine()
	tests := []struct {
		name string
		o    Order
		want string
	}{
		{"missing symbol", order("o1", "u1", "", SideBuy, TypeLimit, 10, 100), "missing symbol"},
		{"missing order_id", Order{UserID: "u1", Symbol: "AAPL", Side: SideBuy, Type: TypeLimit, Quantity: 10, Price: 100}, "missing"},
		{"zero quantity", order("o1", "u1", "AAPL", SideBuy, TypeLimit, 0, 100), "quantity"},
		{"negative quantity", order("o1", "u1", "AAPL", SideBuy, TypeLimit, -5, 100), "quantity"},
		{"limit zero price", order("o1", "u1", "AAPL", SideBuy, TypeLimit, 10, 0), "positive price"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := eng.Submit(tt.o)
			if res.Accepted {
				t.Errorf("expected rejected, got accepted")
			}
			if res.Reject == "" {
				t.Errorf("expected non-empty Reject, got %q", res.Reject)
			}
			if len(res.Fills) != 0 {
				t.Errorf("expected no fills for invalid order, got %d", len(res.Fills))
			}
		})
	}
}

// TestNoMatchWhenPricesDontCross verifies limit orders rest on book when no counterparty.
func TestNoMatchWhenPricesDontCross(t *testing.T) {
	eng := NewEngine()
	// Buy at 100, sell at 101: no cross
	resBuy := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	if !resBuy.Accepted || len(resBuy.Fills) != 0 {
		t.Fatalf("buy should be accepted with no fills: accepted=%v fills=%d", resBuy.Accepted, len(resBuy.Fills))
	}
	resSell := eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 101))
	if !resSell.Accepted || len(resSell.Fills) != 0 {
		t.Fatalf("sell should be accepted with no fills: accepted=%v fills=%d", resSell.Accepted, len(resSell.Fills))
	}
	bids, asks, _ := eng.OrderBookSnapshot("AAPL", 10)
	if len(bids) != 1 || bids[0].Price != 100 || bids[0].Qty != 10 {
		t.Errorf("expected one bid 100@10, got %+v", bids)
	}
	if len(asks) != 1 || asks[0].Price != 101 || asks[0].Qty != 10 {
		t.Errorf("expected one ask 101@10, got %+v", asks)
	}
}

// TestFullMatchSamePrice verifies one buy and one sell at same price fully match.
func TestFullMatchSamePrice(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 100))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	if !res.Accepted {
		t.Fatalf("expected accepted: %s", res.Reject)
	}
	if len(res.Fills) != 1 {
		t.Fatalf("expected 1 fill, got %d", len(res.Fills))
	}
	f := res.Fills[0]
	if f.Quantity != 10 || f.Price != 100 || f.BuyOrderID != "b1" || f.SellOrderID != "s1" {
		t.Errorf("fill: want qty=10 price=100 buy=b1 sell=s1, got qty=%.0f price=%.0f buy=%s sell=%s",
			f.Quantity, f.Price, f.BuyOrderID, f.SellOrderID)
	}
	if res.Order.Status != StatusFilled || res.Order.FilledQuantity != 10 {
		t.Errorf("order should be filled: status=%v filled=%.0f", res.Order.Status, res.Order.FilledQuantity)
	}
	bids, asks, _ := eng.OrderBookSnapshot("AAPL", 10)
	if len(bids) != 0 || len(asks) != 0 {
		t.Errorf("book should be empty after full match: bids=%d asks=%d", len(bids), len(asks))
	}
}

// TestPriceTimePriority verifies at same price, first order in gets filled first.
func TestPriceTimePriority(t *testing.T) {
	eng := NewEngine()
	// Two sells at 100: s1 first, s2 second. One buy for 15: should fill s1 (10) then s2 (5).
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 100))
	eng.Submit(order("s2", "u3", "AAPL", SideSell, TypeLimit, 10, 100))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 15, 100))
	if !res.Accepted {
		t.Fatalf("accepted: %s", res.Reject)
	}
	if len(res.Fills) != 2 {
		t.Fatalf("expected 2 fills (10 + 5), got %d", len(res.Fills))
	}
	if res.Fills[0].SellOrderID != "s1" || res.Fills[0].Quantity != 10 {
		t.Errorf("first fill should be s1@10, got sell=%s qty=%.0f", res.Fills[0].SellOrderID, res.Fills[0].Quantity)
	}
	if res.Fills[1].SellOrderID != "s2" || res.Fills[1].Quantity != 5 {
		t.Errorf("second fill should be s2@5, got sell=%s qty=%.0f", res.Fills[1].SellOrderID, res.Fills[1].Quantity)
	}
	// Remaining on book: s2 has 5 left
	_, asks, _ := eng.OrderBookSnapshot("AAPL", 10)
	if len(asks) != 1 || asks[0].Qty != 5 {
		t.Errorf("expected one ask level with qty 5, got %+v", asks)
	}
}

// TestPartialFill verifies incoming order is partially filled and remainder rests on book.
func TestPartialFill(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 5, 100))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	if !res.Accepted {
		t.Fatalf("accepted: %s", res.Reject)
	}
	if len(res.Fills) != 1 || res.Fills[0].Quantity != 5 {
		t.Fatalf("expected 1 fill of 5, got %d fills", len(res.Fills))
	}
	if res.Order.FilledQuantity != 5 || res.Order.Status != StatusPartiallyFilled {
		t.Errorf("buy order should be partially filled 5: filled=%.0f status=%v", res.Order.FilledQuantity, res.Order.Status)
	}
	bids, _, _ := eng.OrderBookSnapshot("AAPL", 10)
	if len(bids) != 1 || bids[0].Qty != 5 {
		t.Errorf("remaining 5 should be on book: %+v", bids)
	}
}

// TestSellMatchesBestBid verifies sell matches against highest bid first.
func TestSellMatchesBestBid(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 98))
	eng.Submit(order("b2", "u2", "AAPL", SideBuy, TypeLimit, 10, 100))
	eng.Submit(order("b3", "u3", "AAPL", SideBuy, TypeLimit, 10, 99))
	res := eng.Submit(order("s1", "u4", "AAPL", SideSell, TypeLimit, 10, 99))
	if !res.Accepted {
		t.Fatalf("accepted: %s", res.Reject)
	}
	// Best bid is 100; we sell at 99 so we match 100 (bid >= our price). So we match b2 at 100.
	if len(res.Fills) != 1 {
		t.Fatalf("expected 1 fill, got %d", len(res.Fills))
	}
	if res.Fills[0].Price != 100 || res.Fills[0].BuyOrderID != "b2" {
		t.Errorf("sell should match best bid (b2@100): got price=%.0f buy=%s", res.Fills[0].Price, res.Fills[0].BuyOrderID)
	}
}

// TestBuyMatchesBestAsk verifies buy matches against lowest ask first.
func TestBuyMatchesBestAsk(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 102))
	eng.Submit(order("s2", "u3", "AAPL", SideSell, TypeLimit, 10, 100))
	eng.Submit(order("s3", "u4", "AAPL", SideSell, TypeLimit, 10, 101))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 102))
	if !res.Accepted {
		t.Fatalf("accepted: %s", res.Reject)
	}
	if len(res.Fills) != 1 {
		t.Fatalf("expected 1 fill, got %d", len(res.Fills))
	}
	if res.Fills[0].Price != 100 || res.Fills[0].SellOrderID != "s2" {
		t.Errorf("buy should match best ask (s2@100): got price=%.0f sell=%s", res.Fills[0].Price, res.Fills[0].SellOrderID)
	}
}

// TestCancelRemovesFromBook verifies cancel removes resting order and does not match later.
func TestCancelRemovesFromBook(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	ok, o := eng.Cancel("AAPL", "b1")
	if !ok || o == nil {
		t.Fatalf("cancel should succeed: ok=%v", ok)
	}
	if o.Status != StatusCancelled {
		t.Errorf("order status should be Cancelled, got %v", o.Status)
	}
	bids, _, _ := eng.OrderBookSnapshot("AAPL", 10)
	if len(bids) != 0 {
		t.Errorf("book should have no bids after cancel: %+v", bids)
	}
	// Submit sell: should not match (buy was cancelled)
	res := eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 100))
	if len(res.Fills) != 0 {
		t.Errorf("expected no fills after cancel, got %d", len(res.Fills))
	}
}

// TestMultipleSymbols verifies books are isolated per symbol.
func TestMultipleSymbols(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 100))
	eng.Submit(order("s2", "u3", "GOOG", SideSell, TypeLimit, 5, 200))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	if len(res.Fills) != 1 || res.Fills[0].Symbol != "AAPL" {
		t.Fatalf("AAPL buy should only match AAPL: %+v", res.Fills)
	}
	_, googAsks, _ := eng.OrderBookSnapshot("GOOG", 10)
	if len(googAsks) != 1 || googAsks[0].Qty != 5 {
		t.Errorf("GOOG book unchanged: %+v", googAsks)
	}
}

// TestLimitBuyDoesNotCrossWhenAskAbovePrice verifies buy does not match ask above its limit.
func TestLimitBuyDoesNotCrossWhenAskAbovePrice(t *testing.T) {
	eng := NewEngine()
	eng.Submit(order("s1", "u2", "AAPL", SideSell, TypeLimit, 10, 105))
	res := eng.Submit(order("b1", "u1", "AAPL", SideBuy, TypeLimit, 10, 100))
	if len(res.Fills) != 0 {
		t.Fatalf("buy at 100 should not match ask at 105: %d fills", len(res.Fills))
	}
	if res.Order.Status != StatusPending {
		t.Errorf("order should rest pending, got %v", res.Order.Status)
	}
}

// TestOrderBookSnapshotEmptyReturnsNonNilSlices ensures empty book returns [] not nil (JSON "[]" not "null").
func TestOrderBookSnapshotEmptyReturnsNonNilSlices(t *testing.T) {
	eng := NewEngine()
	bids, asks, seq := eng.OrderBookSnapshot("AAPL", 10)
	if bids == nil {
		t.Error("bids should not be nil when empty")
	}
	if asks == nil {
		t.Error("asks should not be nil when empty")
	}
	if seq != 0 {
		t.Errorf("sequence for new engine should be 0, got %d", seq)
	}
}
