package user

import (
	"testing"
	"time"
)

const testSecret = "test-secret-key"

func TestIssueAndValidateToken(t *testing.T) {
	token, err := IssueToken("user-1", "0xabc", testSecret, time.Hour)
	if err != nil {
		t.Fatalf("IssueToken: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	claims, err := ValidateToken(token, testSecret)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}
	if claims.UserID != "user-1" || claims.Wallet != "0xabc" {
		t.Errorf("claims: %+v", claims)
	}
}

func TestValidateTokenWrongSecret(t *testing.T) {
	token, _ := IssueToken("user-1", "0x", testSecret, time.Hour)
	_, err := ValidateToken(token, "wrong-secret")
	if err == nil {
		t.Error("expected error for wrong secret")
	}
}

func TestValidateTokenTampered(t *testing.T) {
	token, _ := IssueToken("user-1", "0x", testSecret, time.Hour)
	// Tamper: flip one byte
	b := []byte(token)
	if len(b) > 10 {
		b[10] ^= 0xff
	}
	_, err := ValidateToken(string(b), testSecret)
	if err == nil {
		t.Error("expected error for tampered token")
	}
}

func TestIssueTokenEmptySecret(t *testing.T) {
	_, err := IssueToken("u", "w", "", time.Hour)
	if err == nil {
		t.Error("expected error for empty secret")
	}
}
