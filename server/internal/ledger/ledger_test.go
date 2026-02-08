package ledger

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppendAndGetChain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ledger.json")
	l, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	blockID, hash, err := l.Append("t1", "AAPL", "u1", "u2", 10, 100.5, 12345)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if blockID == "" || hash == "" {
		t.Errorf("expected non-empty block_id and hash")
	}
	blocks, total, err := l.GetChain(0, 10)
	if err != nil {
		t.Fatalf("GetChain: %v", err)
	}
	if total != 1 || len(blocks) != 1 {
		t.Fatalf("expected 1 block, got total=%d len=%d", total, len(blocks))
	}
	if blocks[0].TradeID != "t1" || blocks[0].Symbol != "AAPL" || blocks[0].Quantity != 10 || blocks[0].Price != 100.5 {
		t.Errorf("block content: got %+v", blocks[0])
	}
	if blocks[0].PreviousHash != "0" {
		t.Errorf("first block previous_hash should be 0, got %s", blocks[0].PreviousHash)
	}
}

func TestChainIntegrity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ledger.json")
	l, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	for i := 0; i < 5; i++ {
		_, _, err := l.Append("t"+string(rune('1'+i)), "AAPL", "buyer", "seller", float64(i+1), 100, 0)
		if err != nil {
			t.Fatalf("Append %d: %v", i, err)
		}
	}
	ok, idx := l.VerifyChain()
	if !ok {
		t.Fatalf("VerifyChain failed at index %d", idx)
	}
}

func TestPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ledger.json")
	l1, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	_, _, err = l1.Append("t1", "GOOG", "u1", "u2", 5, 200, 0)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	l2, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger (reload): %v", err)
	}
	blocks, total, err := l2.GetChain(0, 10)
	if err != nil {
		t.Fatalf("GetChain: %v", err)
	}
	if total != 1 || len(blocks) != 1 || blocks[0].Symbol != "GOOG" {
		t.Errorf("after reload: total=%d blocks=%+v", total, blocks)
	}
}

func TestAppendRejectEmpty(t *testing.T) {
	dir := t.TempDir()
	l, err := NewLedger(filepath.Join(dir, "l.json"))
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	_, _, err = l.Append("", "AAPL", "u1", "u2", 1, 100, 0)
	if err == nil {
		t.Error("expected error for empty trade_id")
	}
	_, _, err = l.Append("t1", "", "u1", "u2", 1, 100, 0)
	if err == nil {
		t.Error("expected error for empty symbol")
	}
}

func TestGetChainPagination(t *testing.T) {
	dir := t.TempDir()
	l, err := NewLedger(filepath.Join(dir, "l.json"))
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	for i := 0; i < 5; i++ {
		l.Append("t"+string(rune('1'+i)), "X", "a", "b", 1, 1, 0)
	}
	blocks, total, _ := l.GetChain(2, 2)
	if total != 5 || len(blocks) != 2 {
		t.Errorf("GetChain(2,2): total=%d len=%d", total, len(blocks))
	}
	blocks, total, _ = l.GetChain(10, 5)
	if total != 5 || len(blocks) != 0 {
		t.Errorf("GetChain(10,5) should return empty: total=%d len=%d", total, len(blocks))
	}
}

func TestTamperedChainFailsVerify(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "l.json")
	l, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	l.Append("t1", "AAPL", "u1", "u2", 10, 100, 0)
	l.Append("t2", "AAPL", "u2", "u3", 5, 101, 0)
	l.mu.Lock()
	l.blocks[0].Quantity = 999 // tamper: block 1's previous_hash no longer matches hash(block0)
	l.mu.Unlock()
	ok, idx := l.VerifyChain()
	if ok {
		t.Error("VerifyChain should fail after tampering")
	}
	if idx != 1 {
		t.Errorf("VerifyChain should fail at index 1, got %d", idx)
	}
}

func TestNewLedgerCreatesFileOnFirstAppend(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "new", "ledger.json")
	l, err := NewLedger(path)
	if err != nil {
		t.Fatalf("NewLedger: %v", err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("file should not exist before first append")
	}
	_, _, err = l.Append("t1", "X", "a", "b", 1, 1, 0)
	if err != nil {
		t.Fatalf("Append: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("ledger file not created after append: %v", err)
	}
}
