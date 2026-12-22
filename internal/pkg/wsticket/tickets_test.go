package wsticket

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStoreIssueAndConsume(t *testing.T) {
	s := NewStore(200 * time.Millisecond)

	ticket, err := s.Issue(42, "alice")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if ticket == "" {
		t.Fatal("expected non-empty ticket")
	}

	uid, uname, ok := s.Consume(ticket)
	if !ok || uid != 42 || uname != "alice" {
		t.Fatalf("first Consume got (%d, %q, %v), want (42, alice, true)", uid, uname, ok)
	}

	// Replay must fail
	if _, _, ok := s.Consume(ticket); ok {
		t.Fatal("expected replay Consume to fail")
	}

	// Empty ticket must fail
	if _, _, ok := s.Consume(""); ok {
		t.Fatal("expected empty Consume to fail")
	}
}

func TestStoreExpiry(t *testing.T) {
	s := NewStore(10 * time.Millisecond)
	ticket, err := s.Issue(7, "bob")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	time.Sleep(25 * time.Millisecond)
	if _, _, ok := s.Consume(ticket); ok {
		t.Fatal("expected expired ticket Consume to fail")
	}
}

func TestStoreConcurrentConsume(t *testing.T) {
	s := NewStore(time.Second)
	ticket, err := s.Issue(99, "charlie")
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}

	var wins int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, ok := s.Consume(ticket); ok {
				atomic.AddInt32(&wins, 1)
			}
		}()
	}
	wg.Wait()

	if wins != 1 {
		t.Fatalf("expected exactly 1 goroutine to consume ticket, got %d", wins)
	}
}
