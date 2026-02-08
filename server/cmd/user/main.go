package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/stock-brokerage/server/internal/user"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-in-production"
	}
	store := user.NewStore()

	// POST /auth/sign-in — Mock EIP-4361 (Sign-In with Ethereum)
	http.HandleFunc("/auth/sign-in", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Address   string `json:"address"`
			Signature string `json:"signature"`
			Message   string `json:"message"`
			Nonce     string `json:"nonce"`
			Email     string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad request: "+err.Error(), http.StatusBadRequest)
			return
		}
		if !user.MockVerifyEIP4361(req.Address, req.Signature, req.Message, req.Nonce) {
			http.Error(w, "invalid signature or address", http.StatusUnauthorized)
			return
		}
		u, _ := store.Create(req.Address, req.Email)
		token, err := user.IssueToken(u.ID, u.WalletAddress, secret, 24*time.Hour)
		if err != nil {
			http.Error(w, "failed to issue token", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"jwt":  token,
			"user": u,
		})
	})

	// GET /auth/me — return current user from Bearer JWT
	http.HandleFunc("/auth/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		auth := r.Header.Get("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}
		tokenString := strings.TrimPrefix(auth, "Bearer ")
		claims, err := user.ValidateToken(tokenString, secret)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		u := store.GetByID(claims.UserID)
		if u == nil {
			http.Error(w, "user not found", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(u)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "50051"
	}
	log.Printf("User service listening on %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
