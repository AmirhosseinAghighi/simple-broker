package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Record is one block in the chain (mirrors proto LedgerRecord).
type Record struct {
	BlockID      string  `json:"block_id"`
	PreviousHash string  `json:"previous_hash"`
	Timestamp    int64   `json:"timestamp"`
	TradeID      string  `json:"trade_id"`
	Symbol       string  `json:"symbol"`
	BuyerUserID  string  `json:"buyer_user_id"`
	SellerUserID string  `json:"seller_user_id"`
	Quantity     float64 `json:"quantity"`
	Price        float64 `json:"price"`
	PayloadHash  string  `json:"payload_hash"`
}

// TradePayload is hashed to produce PayloadHash.
type TradePayload struct {
	TradeID      string  `json:"trade_id"`
	Symbol       string  `json:"symbol"`
	BuyerUserID  string  `json:"buyer_user_id"`
	SellerUserID string  `json:"seller_user_id"`
	Quantity     float64 `json:"quantity"`
	Price        float64 `json:"price"`
	Timestamp    int64   `json:"timestamp"`
}

// Ledger is a persistent, append-only chain stored as JSON.
type Ledger struct {
	mu       sync.RWMutex
	path     string
	blocks   []Record
	genesis  string
	lastHash string
}

// NewLedger loads or creates a ledger at path (e.g. /data/ledger.json).
func NewLedger(path string) (*Ledger, error) {
	l := &Ledger{path: path, genesis: "0"}
	if err := l.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(l.blocks) == 0 {
		l.lastHash = l.genesis
	}
	return l, nil
}

func (l *Ledger) load() error {
	data, err := os.ReadFile(l.path)
	if err != nil {
		return err
	}
	var blocks []Record
	if err := json.Unmarshal(data, &blocks); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.blocks = blocks
	if len(blocks) > 0 {
		l.lastHash = hashRecord(&blocks[len(blocks)-1])
	} else {
		l.lastHash = l.genesis
	}
	return nil
}

func (l *Ledger) save() error {
	l.mu.RLock()
	data, err := json.MarshalIndent(l.blocks, "", "  ")
	l.mu.RUnlock()
	if err != nil {
		return err
	}
	dir := filepath.Dir(l.path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(l.path, data, 0644)
}

// Append adds a block for the given trade. Returns block ID and hash, or error.
func (l *Ledger) Append(tradeID, symbol, buyerUserID, sellerUserID string, quantity, price float64, timestamp int64) (blockID, hash string, err error) {
	if tradeID == "" || symbol == "" {
		return "", "", fmt.Errorf("trade_id and symbol required")
	}
	payload := TradePayload{
		TradeID: tradeID, Symbol: symbol,
		BuyerUserID: buyerUserID, SellerUserID: sellerUserID,
		Quantity: quantity, Price: price, Timestamp: timestamp,
	}
	payloadHash := hashPayload(&payload)
	blockID = uuid.New().String()
	now := time.Now().UTC().Unix()
	l.mu.Lock()
	prevHash := l.lastHash
	rec := Record{
		BlockID:      blockID,
		PreviousHash: prevHash,
		Timestamp:    now,
		TradeID:      tradeID,
		Symbol:       symbol,
		BuyerUserID:  buyerUserID,
		SellerUserID: sellerUserID,
		Quantity:     quantity,
		Price:        price,
		PayloadHash:  payloadHash,
	}
	hash = hashRecord(&rec)
	l.lastHash = hash
	l.blocks = append(l.blocks, rec)
	l.mu.Unlock()
	if err := l.save(); err != nil {
		return "", "", err
	}
	return blockID, hash, nil
}

// GetChain returns blocks from fromIndex, up to limit. totalBlocks is total length.
func (l *Ledger) GetChain(fromIndex int, limit int) (blocks []Record, totalBlocks int, err error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	totalBlocks = len(l.blocks)
	if fromIndex < 0 {
		fromIndex = 0
	}
	if fromIndex >= totalBlocks {
		return nil, totalBlocks, nil
	}
	end := fromIndex + limit
	if limit <= 0 || end > totalBlocks {
		end = totalBlocks
	}
	// Return copies so caller cannot mutate.
	out := make([]Record, end-fromIndex)
	copy(out, l.blocks[fromIndex:end])
	return out, totalBlocks, nil
}

// VerifyChain checks that each block's previous_hash matches the previous block's hash.
func (l *Ledger) VerifyChain() (bool, int) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	prev := l.genesis
	for i := range l.blocks {
		if l.blocks[i].PreviousHash != prev {
			return false, i
		}
		prev = hashRecord(&l.blocks[i])
	}
	return true, -1
}

func hashRecord(r *Record) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%s|%s|%s|%s|%.6f|%.6f|%s",
		r.BlockID, r.PreviousHash, r.Timestamp, r.TradeID, r.Symbol,
		r.BuyerUserID, r.SellerUserID, r.Quantity, r.Price, r.PayloadHash)))
	return hex.EncodeToString(h[:])
}

func hashPayload(p *TradePayload) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s|%.6f|%.6f|%d",
		p.TradeID, p.Symbol, p.BuyerUserID, p.SellerUserID, p.Quantity, p.Price, p.Timestamp)))
	return hex.EncodeToString(h[:])
}
