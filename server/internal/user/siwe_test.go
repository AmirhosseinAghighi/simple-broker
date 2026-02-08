package user

import (
	"testing"
)

func TestMockVerifyEIP4361(t *testing.T) {
	tests := []struct {
		name      string
		address   string
		signature string
		message   string
		nonce     string
		want      bool
	}{
		{"empty address rejected", "", "sig", "msg", "n", false},
		{"address only (mock) accepted", "0xabc", "", "", "", true},
		{"with signature accepted", "0xdef", "0x123", "hello", "nonce1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MockVerifyEIP4361(tt.address, tt.signature, tt.message, tt.nonce)
			if got != tt.want {
				t.Errorf("MockVerifyEIP4361() = %v, want %v", got, tt.want)
			}
		})
	}
}
