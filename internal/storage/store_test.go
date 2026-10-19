package storage

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestSetGet(t *testing.T) {
	s := NewStore()
	s.Set("k", "v", time.Time{})
	got, err := s.Get("k")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "v" {
		t.Fatalf("got %q, want %q", got, "v")
	}
}

func TestGetMissing(t *testing.T) {
	s := NewStore()
	got, err := s.Get("nope")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestGetExpired(t *testing.T) {
	s := NewStore()
	s.Set("k", "v", time.Now().Add(-time.Second))
	got, _ := s.Get("k")
	if got != "" {
		t.Fatalf("expected expired key to be gone, got %q", got)
	}
}

func TestGetWrongType(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a")
	if _, err := s.Get("k"); err != ErrWrongType {
		t.Fatalf("expected ErrWrongType, got %v", err)
	}
}

func TestRPushLPushOrder(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a", "b")
	s.LPush("k", "z")
	got, err := s.LRange("k", 0, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"z", "a", "b"}
	if !equalStrings(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestLRangeNegative(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a", "b", "c", "d")
	got, err := s.LRange("k", -2, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"c", "d"}) {
		t.Fatalf("got %v", got)
	}
}

func TestLRangeOutOfBounds(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a", "b")
	got, err := s.LRange("k", 5, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected empty, got %v", got)
	}
}

func TestLPop(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a", "b", "c")
	got, err := s.LPop("k", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"a", "b"}) {
		t.Fatalf("got %v", got)
	}
	// Remaining element should be "c".
	rest, _ := s.LRange("k", 0, -1)
	if !equalStrings(rest, []string{"c"}) {
		t.Fatalf("remaining %v", rest)
	}
}

func TestLPopCountExceeds(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a", "b")
	got, err := s.LPop("k", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !equalStrings(got, []string{"a", "b"}) {
		t.Fatalf("got %v", got)
	}
	// Key should be deleted once the list is empty.
	if n, _ := s.LLen("k"); n != 0 {
		t.Fatalf("expected key deleted, LLen=%d", n)
	}
}

func TestLPopWrongType(t *testing.T) {
	s := NewStore()
	s.Set("k", "v", time.Time{})
	if _, err := s.LPop("k", 1); err != ErrWrongType {
		t.Fatalf("expected ErrWrongType, got %v", err)
	}
}

func TestBLPopTimeout(t *testing.T) {
	s := NewStore()
	_, ok, err := s.BLPop("k", 50*time.Millisecond)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatal("expected timeout, got a value")
	}
}

func TestBLPopImmediate(t *testing.T) {
	s := NewStore()
	s.RPush("k", "a")
	val, ok, err := s.BLPop("k", 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok || val != "a" {
		t.Fatalf("got (%q, %v), want (a, true)", val, ok)
	}
}

func TestBLPopWake(t *testing.T) {
	s := NewStore()
	done := make(chan string, 1)
	go func() {
		val, ok, _ := s.BLPop("k", 2*time.Second)
		if ok {
			done <- val
		}
	}()

	time.Sleep(100 * time.Millisecond) // let the goroutine register as blocked
	s.RPush("k", "x")

	select {
	case val := <-done:
		if val != "x" {
			t.Fatalf("got %q, want x", val)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for BLPOP to be woken")
	}
}

func TestXAddAutoID(t *testing.T) {
	s := NewStore()
	id1, err := s.XAdd("s", "*", []string{"f", "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	id2, err := s.XAdd("s", "*", []string{"f", "2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a, _ := parseStreamID(id1)
	b, _ := parseStreamID(id2)
	if !b.GreaterThan(a) {
		t.Fatalf("expected %s > %s", id2, id1)
	}
}

func TestXAddExplicitID(t *testing.T) {
	s := NewStore()
	id, err := s.XAdd("s", "10-0", []string{"f", "1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != "10-0" {
		t.Fatalf("got id %q", id)
	}
	// A smaller ID must be rejected.
	if _, err := s.XAdd("s", "5-0", []string{"f", "2"}); err == nil {
		t.Fatal("expected error for smaller stream ID")
	}
}

func TestXRange(t *testing.T) {
	s := NewStore()
	s.XAdd("s", "1-0", []string{"f", "1"})
	s.XAdd("s", "2-0", []string{"f", "2"})
	s.XAdd("s", "3-0", []string{"f", "3"})

	got, err := s.XRange("s", "2-0", "3-0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].ID != "2-0" || got[1].ID != "3-0" {
		t.Fatalf("got %+v", got)
	}

	all, err := s.XRange("s", "-", "+")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(all))
	}
}

// TestConcurrentAccess exercises the store from many goroutines. Run with
// `go test -race` to verify the locking fixes.
func TestConcurrentAccess(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := "str" + strconv.Itoa(i%10)
			lkey := "list" + strconv.Itoa(i%10)
			s.Set(key, "v", time.Time{})
			s.Get(key)
			s.RPush(lkey, "x")
			s.LPush(lkey, "y")
			s.LRange(lkey, 0, -1)
			s.LLen(lkey)
			s.LPop(lkey, 1)
		}(i)
	}
	wg.Wait()
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
