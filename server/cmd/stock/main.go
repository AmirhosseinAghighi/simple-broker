package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/stock-brokerage/server/internal/stock"
)

func main() {
	store := stock.NewStore()

	http.HandleFunc("/stocks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		filter := r.URL.Query().Get("symbol_filter")
		list := store.List(filter)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"stocks": list, "total_count": len(list)})
	})

	http.HandleFunc("/stock/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		symbol := strings.TrimPrefix(r.URL.Path, "/stock/")
		if symbol == "" {
			http.Error(w, "symbol required", http.StatusBadRequest)
			return
		}
		st, ok := store.Get(symbol)
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"stock": st})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50050"
	}
	log.Printf("Stock service listening on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
