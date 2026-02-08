package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/websocket"
	"github.com/nats-io/nats.go"
	"github.com/stock-brokerage/server/internal/notify"
)

const subjectTradesMatched = "trades.matched"

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func main() {
	hub := notify.NewHub()

	natsURL := os.Getenv("NATS_URL")
	if natsURL != "" {
		nc, err := nats.Connect(natsURL)
		if err != nil {
			log.Printf("nats connect: %v (continuing without NATS)", err)
		} else {
			defer nc.Drain()
			_, err = nc.Subscribe(subjectTradesMatched, func(m *nats.Msg) {
				// Forward raw JSON to all WebSocket clients (trade event).
				payload := append([]byte(`{"type":"trade","data":`), m.Data...)
				payload = append(payload, '}')
				hub.Broadcast(payload)
			})
			if err != nil {
				log.Printf("nats subscribe: %v", err)
			} else {
				log.Printf("subscribed to %s", subjectTradesMatched)
			}
		}
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws upgrade: %v", err)
			return
		}
		defer conn.Close()

		ch := hub.Register()
		defer hub.Unregister(ch)

		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		conn.SetPongHandler(func(string) error {
			conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			return nil
		})

		go func() {
			ticker := time.NewTicker(30 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}()

		for msg := range ch {
			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		}
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		n := hub.ClientCount()
		w.Write([]byte(`{"ok":true,"clients":` + strconv.Itoa(n) + `}`))
	})

	wsPort := os.Getenv("WS_PORT")
	if wsPort == "" {
		wsPort = "8081"
	}
	log.Printf("Notification service WebSocket on %s", wsPort)
	log.Fatal(http.ListenAndServe(":"+wsPort, nil))
}
