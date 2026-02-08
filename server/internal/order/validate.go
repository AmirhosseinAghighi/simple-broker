package order

import "fmt"

// ValidateOrder checks symbol, side, quantity, and price for limit orders.
func ValidateOrder(symbol, side, orderType string, quantity, price float64) error {
	if symbol == "" {
		return fmt.Errorf("symbol required")
	}
	if side != "buy" && side != "sell" && side != "BUY" && side != "SELL" {
		return fmt.Errorf("side must be buy or sell")
	}
	if quantity <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	if orderType == "limit" || orderType == "LIMIT" {
		if price <= 0 {
			return fmt.Errorf("limit order requires positive price")
		}
	}
	return nil
}
