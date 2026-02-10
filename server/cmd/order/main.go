package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/stock-brokerage/server/internal/order"
)

func hasScheme(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

const subjectTradesMatched = "trades.matched"

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("nats connect: %v", err)
	}
	defer nc.Drain()

	matchingURL := os.Getenv("MATCHING_ENGINE_URL")
	if matchingURL == "" {
		matchingURL = os.Getenv("MATCHING_ENGINE_ADDR")
		if matchingURL != "" && !hasScheme(matchingURL) {
			matchingURL = "http://" + matchingURL
		}
	}
	if matchingURL == "" {
		matchingURL = "http://localhost:50053"
	}

	http.HandleFunc("/order", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			UserID   string  `json:"user_id"`
			Symbol   string  `json:"symbol"`
			Side     string  `json:"side"`
			Type     string  `json:"type"`
			Quantity float64 `json:"quantity"`
			Price    float64 `json:"price"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if err := order.ValidateOrder(req.Symbol, req.Side, req.Type, req.Quantity, req.Price); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		orderID := uuid.New().String()
		body, _ := json.Marshal(map[string]interface{}{
			"order_id": orderID,
			"user_id":  req.UserID,
			"symbol":   req.Symbol,
			"side":     req.Side,
			"type":     req.Type,
			"quantity": req.Quantity,
			"price":    req.Price,
		})
		resp, err := http.Post(matchingURL+"/submit", "application/json", bytes.NewReader(body))
		if err != nil {
			http.Error(w, "matching engine: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		var matchResp struct {
			Accepted bool `json:"accepted"`
			Reject   string `json:"reject"`
			Order    struct {
				OrderID        string  `json:"OrderID"`
				UserID         string  `json:"UserID"`
				Symbol         string  `json:"Symbol"`
				Status         int     `json:"Status"`
				FilledQuantity float64 `json:"FilledQuantity"`
			} `json:"order"`
			Fills []struct {
				TradeID      string  `json:"TradeID"`
				Symbol       string  `json:"Symbol"`
				BuyOrderID   string  `json:"BuyOrderID"`
				SellOrderID  string  `json:"SellOrderID"`
				BuyerUserID  string  `json:"BuyerUserID"`
				SellerUserID string  `json:"SellerUserID"`
				Quantity     float64 `json:"Quantity"`
				Price        float64 `json:"Price"`
				Timestamp    string  `json:"Timestamp"`
			} `json:"fills"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&matchResp); err != nil {
			http.Error(w, "matching response: "+err.Error(), http.StatusBadGateway)
			return
		}
		if !matchResp.Accepted {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"order_id": orderID, "reject": matchResp.Reject})
			return
		}
		for _, f := range matchResp.Fills {
			ev := map[string]interface{}{
				"trade_id":       f.TradeID,
				"symbol":         f.Symbol,
				"buy_order_id":   f.BuyOrderID,
				"sell_order_id":  f.SellOrderID,
				"buyer_user_id":  f.BuyerUserID,
				"seller_user_id": f.SellerUserID,
				"quantity":       f.Quantity,
				"price":          f.Price,
				"timestamp":      time.Now().UTC().Unix(),
			}
			data, _ := json.Marshal(ev)
			if err := nc.Publish(subjectTradesMatched, data); err != nil {
				log.Printf("nats publish: %v", err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"order_id": orderID,
			"accepted": true,
			"order":    matchResp.Order,
			"fills":    matchResp.Fills,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50052"
	}
	log.Printf("Order service listening on %s (matching: %s, nats: %s)", port, matchingURL, natsURL)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
