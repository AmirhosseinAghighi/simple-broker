package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/stock-brokerage/server/internal/matching"
)

func main() {
	engine := matching.NewEngine()

	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			OrderID   string  `json:"order_id"`
			UserID    string  `json:"user_id"`
			Symbol    string  `json:"symbol"`
			Side      string  `json:"side"`
			Type      string  `json:"type"`
			Quantity  float64 `json:"quantity"`
			Price     float64 `json:"price"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		side := matching.SideBuy
		if req.Side == "sell" || req.Side == "SELL" {
			side = matching.SideSell
		}
		orderType := matching.TypeLimit
		if req.Type == "market" || req.Type == "MARKET" {
			orderType = matching.TypeMarket
		}
		o := matching.Order{
			OrderID:   req.OrderID,
			UserID:    req.UserID,
			Symbol:    req.Symbol,
			Side:      side,
			Type:      orderType,
			Quantity:  req.Quantity,
			Price:     req.Price,
			CreatedAt: time.Now().UTC(),
		}
		res := engine.Submit(o)
		w.Header().Set("Content-Type", "application/json")
		if !res.Accepted {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"accepted": false,
				"reject":   res.Reject,
				"order":    res.Order,
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"accepted": true,
			"order":    res.Order,
			"fills":    res.Fills,
		})
	})

	http.HandleFunc("/cancel", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		symbol := r.URL.Query().Get("symbol")
		orderID := r.URL.Query().Get("order_id")
		if symbol == "" || orderID == "" {
			http.Error(w, "symbol and order_id required", http.StatusBadRequest)
			return
		}
		ok, o := engine.Cancel(symbol, orderID)
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			json.NewEncoder(w).Encode(map[string]interface{}{"cancelled": false})
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"cancelled": true, "order": o})
	})

	http.HandleFunc("/orderbook", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		symbol := r.URL.Query().Get("symbol")
		if symbol == "" {
			http.Error(w, "symbol required", http.StatusBadRequest)
			return
		}
		depth, _ := strconv.Atoi(r.URL.Query().Get("depth"))
		if depth <= 0 {
			depth = 20
		}
		bids, asks, seq := engine.OrderBookSnapshot(symbol, depth)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"symbol": symbol,
			"bids":   bids,
			"asks":   asks,
			"sequence": seq,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50053"
	}
	log.Printf("Matching engine listening on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
