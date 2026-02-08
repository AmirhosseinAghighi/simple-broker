package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/nats-io/nats.go"
	"github.com/stock-brokerage/server/internal/ledger"
)

const subjectTradesMatched = "trades.matched"

func main() {
	path := os.Getenv("LEDGER_PATH")
	if path == "" {
		path = "/data/ledger.json"
	}
	l, err := ledger.NewLedger(path)
	if err != nil {
		log.Fatalf("ledger: %v", err)
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL != "" {
		nc, err := nats.Connect(natsURL)
		if err != nil {
			log.Printf("nats connect: %v (continuing without NATS)", err)
		} else {
			defer nc.Drain()
			_, err = nc.Subscribe(subjectTradesMatched, func(m *nats.Msg) {
				var ev struct {
					TradeID      string  `json:"trade_id"`
					Symbol       string  `json:"symbol"`
					BuyerUserID  string  `json:"buyer_user_id"`
					SellerUserID string  `json:"seller_user_id"`
					Quantity     float64 `json:"quantity"`
					Price        float64 `json:"price"`
					Timestamp    int64   `json:"timestamp"`
				}
				if err := json.Unmarshal(m.Data, &ev); err != nil {
					log.Printf("nats trade message decode: %v", err)
					return
				}
				blockID, hash, err := l.Append(ev.TradeID, ev.Symbol, ev.BuyerUserID, ev.SellerUserID, ev.Quantity, ev.Price, ev.Timestamp)
				if err != nil {
					log.Printf("ledger append: %v", err)
					return
				}
				log.Printf("block appended: %s hash=%s trade=%s", blockID, hash, ev.TradeID)
			})
			if err != nil {
				log.Printf("nats subscribe: %v", err)
			} else {
				log.Printf("subscribed to %s", subjectTradesMatched)
			}
		}
	}

	http.HandleFunc("/append", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			TradeID      string  `json:"trade_id"`
			Symbol       string  `json:"symbol"`
			BuyerUserID  string  `json:"buyer_user_id"`
			SellerUserID string  `json:"seller_user_id"`
			Quantity     float64 `json:"quantity"`
			Price        float64 `json:"price"`
			Timestamp    int64   `json:"timestamp"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		blockID, hash, err := l.Append(req.TradeID, req.Symbol, req.BuyerUserID, req.SellerUserID, req.Quantity, req.Price, req.Timestamp)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"block_id": blockID,
			"hash":     hash,
			"success":  true,
		})
	})

	http.HandleFunc("/chain", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		from, _ := strconv.Atoi(r.URL.Query().Get("from"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 {
			limit = 100
		}
		blocks, total, err := l.GetChain(from, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"blocks":       blocks,
			"total_blocks": total,
		})
	})

	http.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		ok, idx := l.VerifyChain()
		w.Header().Set("Content-Type", "application/json")
		if ok {
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"valid": true})
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"valid": false, "fail_index": idx})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50054"
	}
	log.Printf("Blockchain service listening on %s (ledger: %s)", port, path)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
