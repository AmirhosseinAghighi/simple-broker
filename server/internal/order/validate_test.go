package order

import (
	"testing"
)

func TestValidateOrder(t *testing.T) {
	tests := []struct {
		name      string
		symbol    string
		side      string
		orderType string
		qty       float64
		price     float64
		wantErr   bool
	}{
		{"ok limit buy", "AAPL", "buy", "limit", 10, 100, false},
		{"ok limit sell", "GOOG", "sell", "limit", 5, 200, false},
		{"ok market", "AAPL", "buy", "market", 1, 0, false},
		{"empty symbol", "", "buy", "limit", 10, 100, true},
		{"invalid side", "AAPL", "hold", "limit", 10, 100, true},
		{"zero quantity", "AAPL", "buy", "limit", 0, 100, true},
		{"negative quantity", "AAPL", "buy", "limit", -1, 100, true},
		{"limit zero price", "AAPL", "buy", "limit", 10, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateOrder(tt.symbol, tt.side, tt.orderType, tt.qty, tt.price)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateOrder() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
