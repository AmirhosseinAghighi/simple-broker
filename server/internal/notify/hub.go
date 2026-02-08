package notify

import (
	"log"
	"sync"
)

// Hub broadcasts messages to all registered WebSocket clients.
type Hub struct {
	mu       sync.RWMutex
	clients  map[chan []byte]struct{}
	register chan chan []byte
	unregister chan chan []byte
	broadcast chan []byte
}

// NewHub creates a new hub and starts its run loop.
func NewHub() *Hub {
	h := &Hub{
		clients:    make(map[chan []byte]struct{}),
		register:   make(chan chan []byte),
		unregister: make(chan chan []byte),
		broadcast:  make(chan []byte, 256),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case ch := <-h.register:
			h.mu.Lock()
			h.clients[ch] = struct{}{}
			h.mu.Unlock()
		case ch := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[ch]; ok {
				delete(h.clients, ch)
				close(ch)
			}
			h.mu.Unlock()
		case msg := <-h.broadcast:
			h.mu.RLock()
			for ch := range h.clients {
				select {
				case ch <- msg:
				default:
					// client too slow; skip this message
					log.Printf("notify: client send buffer full, skipping")
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Register adds a send channel and returns it (caller should receive from it and write to WS).
func (h *Hub) Register() chan []byte {
	ch := make(chan []byte, 64)
	h.register <- ch
	return ch
}

// Unregister removes the client's send channel.
func (h *Hub) Unregister(ch chan []byte) {
	h.unregister <- ch
}

// Broadcast sends the message to all connected clients.
func (h *Hub) Broadcast(data []byte) {
	select {
	case h.broadcast <- data:
	default:
		log.Printf("notify: broadcast buffer full, dropping message")
	}
}

// ClientCount returns the number of connected clients (for debugging).
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
