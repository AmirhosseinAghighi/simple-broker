package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/stock-brokerage/server/internal/ledger"
)

const systemUserID = "system" // ledger "seller" for initial allocations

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

	// Portfolio: aggregate positions from ledger (buy - sell per symbol for user_id).
	http.HandleFunc("/portfolio", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			http.Error(w, "user_id required", http.StatusBadRequest)
			return
		}
		blocks, _, err := l.GetChain(0, 100000)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		pos := make(map[string]float64)
		for _, b := range blocks {
			if b.BuyerUserID == userID {
				pos[b.Symbol] += b.Quantity
			}
			if b.SellerUserID == userID {
				pos[b.Symbol] -= b.Quantity
			}
		}
		var positions []map[string]interface{}
		for sym, qty := range pos {
			if qty > 0 {
				positions = append(positions, map[string]interface{}{"symbol": sym, "quantity": qty})
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"user_id": userID, "positions": positions})
	})

	// Seed initial portfolio for a new user (e.g. default holdings). Seller = "system".
	http.HandleFunc("/portfolio/seed", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			UserID    string `json:"user_id"`
			Positions []struct {
				Symbol   string  `json:"symbol"`
				Quantity float64 `json:"quantity"`
			} `json:"positions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if req.UserID == "" || len(req.Positions) == 0 {
			http.Error(w, "user_id and positions required", http.StatusBadRequest)
			return
		}
		now := time.Now().UTC().Unix()
		for _, p := range req.Positions {
			if p.Symbol == "" || p.Quantity <= 0 {
				continue
			}
			_, _, err := l.Append(uuid.New().String(), p.Symbol, req.UserID, systemUserID, p.Quantity, 0.01, now)
			if err != nil {
				http.Error(w, "ledger append: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "user_id": req.UserID})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50054"
	}
	log.Printf("Blockchain service listening on %s (ledger: %s)", port, path)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
