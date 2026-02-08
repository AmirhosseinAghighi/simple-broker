package user

import (
	"testing"
)

func TestStoreCreateAndGet(t *testing.T) {
	s := NewStore()
	u, created := s.Create("0xabc", "a@b.com")
	if !created {
		t.Fatal("expected created true")
	}
	if u.WalletAddress != "0xabc" || u.Email != "a@b.com" || u.ID == "" {
		t.Errorf("got %+v", u)
	}
	byID := s.GetByID(u.ID)
	if byID == nil || byID.WalletAddress != "0xabc" {
		t.Errorf("GetByID: %+v", byID)
	}
	byAddr := s.GetByWallet("0xabc")
	if byAddr == nil || byAddr.ID != u.ID {
		t.Errorf("GetByWallet: %+v", byAddr)
	}
}

func TestStoreCreateIdempotentByWallet(t *testing.T) {
	s := NewStore()
	u1, c1 := s.Create("0xsame", "")
	u2, c2 := s.Create("0xsame", "other@x.com")
	if !c1 || c2 {
		t.Errorf("first create should be new, second should be existing: c1=%v c2=%v", c1, c2)
	}
	if u1.ID != u2.ID {
		t.Errorf("same wallet should return same user: %s vs %s", u1.ID, u2.ID)
	}
}

func TestStoreGetByIDNotFound(t *testing.T) {
	s := NewStore()
	if s.GetByID("nonexistent") != nil {
		t.Error("expected nil")
	}
	if s.GetByWallet("0xnone") != nil {
		t.Error("expected nil")
	}
}
