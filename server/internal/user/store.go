package user

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// User is the domain user (wallet-based for EIP-4361).
type User struct {
	ID             string    `json:"id"`
	WalletAddress  string    `json:"wallet_address"`
	Email          string    `json:"email,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Store is an in-memory user store keyed by wallet address and ID.
type Store struct {
	mu     sync.RWMutex
	byID   map[string]*User
	byAddr map[string]*User
}

// NewStore creates a new in-memory user store.
func NewStore() *Store {
	return &Store{
		byID:   make(map[string]*User),
		byAddr: make(map[string]*User),
	}
}

// GetByID returns the user by ID or nil.
func (s *Store) GetByID(id string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u := s.byID[id]
	if u == nil {
		return nil
	}
	cp := *u
	return &cp
}

// GetByWallet returns the user by wallet address or nil.
func (s *Store) GetByWallet(addr string) *User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u := s.byAddr[addr]
	if u == nil {
		return nil
	}
	cp := *u
	return &cp
}

// Create creates a new user. Returns existing user if wallet already registered.
func (s *Store) Create(walletAddress, email string) (*User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if u := s.byAddr[walletAddress]; u != nil {
		cp := *u
		return &cp, false
	}
	u := &User{
		ID:            newID(),
		WalletAddress: walletAddress,
		Email:         email,
		CreatedAt:     time.Now().UTC(),
	}
	s.byID[u.ID] = u
	s.byAddr[walletAddress] = u
	cp := *u
	return &cp, true
}

// newID returns a unique user ID.
func newID() string {
	return "user-" + uuid.New().String()
}
