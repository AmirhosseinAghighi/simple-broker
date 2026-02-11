package stock

import (
	"math/rand"
	"strings"
	"sync"
	"time"
)

// Stock is a tradeable symbol with (simulated) price info.
type Stock struct {
	Symbol    string  `json:"symbol"`
	Name      string  `json:"name"`
	Currency  string  `json:"currency"`
	LastPrice float64 `json:"last_price"`
	Change24h float64 `json:"change_24h"`
	Volume24h float64 `json:"volume_24h"`
	UpdatedAt int64   `json:"updated_at"`
}

var defaultStocks = []Stock{
	{Symbol: "AAPL", Name: "Apple Inc.", Currency: "USD", LastPrice: 178.50, Change24h: 0.5, Volume24h: 50_000_000},
	{Symbol: "GOOG", Name: "Alphabet Inc.", Currency: "USD", LastPrice: 141.20, Change24h: -0.3, Volume24h: 22_000_000},
	{Symbol: "MSFT", Name: "Microsoft Corp.", Currency: "USD", LastPrice: 378.90, Change24h: 0.8, Volume24h: 18_000_000},
	{Symbol: "AMZN", Name: "Amazon.com Inc.", Currency: "USD", LastPrice: 178.30, Change24h: -0.2, Volume24h: 35_000_000},
	{Symbol: "TSLA", Name: "Tesla Inc.", Currency: "USD", LastPrice: 248.00, Change24h: 1.2, Volume24h: 95_000_000},
	{Symbol: "META", Name: "Meta Platforms", Currency: "USD", LastPrice: 485.00, Change24h: 0.1, Volume24h: 12_000_000},
	{Symbol: "NVDA", Name: "NVIDIA Corp.", Currency: "USD", LastPrice: 495.00, Change24h: 2.1, Volume24h: 45_000_000},
}

// Store holds stocks and simulates price updates.
type Store struct {
	mu     sync.RWMutex
	stocks map[string]Stock
	rng    *rand.Rand
}

// NewStore returns a store with default symbols and starts a simple price sim.
func NewStore() *Store {
	s := &Store{stocks: make(map[string]Stock), rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
	for _, st := range defaultStocks {
		s.stocks[st.Symbol] = st
	}
	go s.simulatePrices()
	return s
}

func (s *Store) simulatePrices() {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for range tick.C {
		s.mu.Lock()
		for sym, st := range s.stocks {
			change := (s.rng.Float64() - 0.5) * 0.02
			newPrice := st.LastPrice * (1 + change)
			if newPrice <= 0 {
				newPrice = st.LastPrice
			}
			st.LastPrice = newPrice
			st.Change24h = change * 100
			st.UpdatedAt = time.Now().UTC().Unix()
			s.stocks[sym] = st
		}
		s.mu.Unlock()
	}
}

// List returns all stocks, optionally filtered by symbol prefix (search).
func (s *Store) List(symbolFilter string) []Stock {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Stock
	for _, st := range s.stocks {
		if symbolFilter == "" || strings.HasPrefix(strings.ToUpper(st.Symbol), strings.ToUpper(symbolFilter)) || strings.Contains(strings.ToLower(st.Name), strings.ToLower(symbolFilter)) {
			out = append(out, st)
		}
	}
	return out
}

// Get returns one stock by symbol.
func (s *Store) Get(symbol string) (Stock, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.stocks[symbol]
	return st, ok
}
