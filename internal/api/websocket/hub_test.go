package websocket

import (
	"sync"
	"testing"
	"time"
)

func TestHubMultiTabAndSafeUnregister(t *testing.T) {
	h := newHub()
	go h.Run()

	c1 := &Client{hub: h, send: make(chan []byte, 4), userID: 10}
	c2 := &Client{hub: h, send: make(chan []byte, 4), userID: 10}

	h.register <- c1
	h.register <- c2

	// Wait briefly for Hub loop to register both
	deadline := time.Now().Add(500 * time.Millisecond)
	for h.ConnectionCount() != 2 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := h.ConnectionCount(); got != 2 {
		t.Fatalf("expected 2 connections, got %d", got)
	}

	payload := []byte(`{"messageType":"chatMessage"}`)
	h.Send <- &Message{ReceiverID: 10, Data: payload}

	for _, c := range []*Client{c1, c2} {
		select {
		case msg := <-c.send:
			if string(msg) != string(payload) {
				t.Fatalf("got %q, want %q", string(msg), string(payload))
			}
		case <-time.After(500 * time.Millisecond):
			t.Fatal("timed out waiting for multi-tab message")
		}
	}

	// Unregister c1 twice concurrently + c2 concurrently must not panic or close twice
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); h.unregister <- c1 }()
	go func() { defer wg.Done(); h.unregister <- c1 }()
	go func() { defer wg.Done(); h.unregister <- c2 }()
	wg.Wait()

	deadline = time.Now().Add(500 * time.Millisecond)
	for h.ConnectionCount() != 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := h.ConnectionCount(); got != 0 {
		t.Fatalf("expected 0 connections after unregister, got %d", got)
	}
}
