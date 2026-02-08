package notify

import (
	"testing"
	"time"
)

func TestHubBroadcastToSingleClient(t *testing.T) {
	h := NewHub()
	ch := h.Register()
	defer h.Unregister(ch)

	h.Broadcast([]byte("hello"))
	select {
	case msg := <-ch:
		if string(msg) != "hello" {
			t.Errorf("got %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("no message received")
	}
}

func TestHubUnregisterClosesChannel(t *testing.T) {
	h := NewHub()
	ch := h.Register()
	h.Unregister(ch)
	_, ok := <-ch
	if ok {
		t.Error("channel should be closed after unregister")
	}
}
