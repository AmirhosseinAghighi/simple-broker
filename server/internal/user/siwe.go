package user

// MockVerifyEIP4361 "verifies" a Sign-In with Ethereum message.
// In production you would verify the signature against the message and recover the address.
// For mock: we only check that address is non-empty and optionally that signature is present.
func MockVerifyEIP4361(address, signature, message, nonce string) bool {
	if address == "" {
		return false
	}
	// Mock: accept any non-empty signature, or no signature in dev.
	if signature == "" && message == "" {
		return true // allow "connect wallet" without real signature in mock
	}
	return true
}
