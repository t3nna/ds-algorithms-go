package main

import "testing"

func TestNewLRUInitializesEmptyState(t *testing.T) {
	cache := newLRU[string, int](2)

	if cache.length != 0 {
		t.Fatalf("length = %d, want 0", cache.length)
	}
	if cache.cap != 2 {
		t.Fatalf("cap = %d, want 2", cache.cap)
	}
	if cache.head != nil {
		t.Fatalf("head = %v, want nil", cache.head)
	}
	if cache.tail != nil {
		t.Fatalf("tail = %v, want nil", cache.tail)
	}
	if len(cache.lookup) != 0 {
		t.Fatalf("lookup len = %d, want 0", len(cache.lookup))
	}
	if len(cache.reverseLookup) != 0 {
		t.Fatalf("reverseLookup len = %d, want 0", len(cache.reverseLookup))
	}
}

func TestLRUGetMissingKey(t *testing.T) {
	cache := newLRU[string, int](2)

	if _, err := cache.Get("missing"); err == nil {
		t.Fatal("Get(missing) error = nil, want error")
	}
}

func TestLRUUpdateAndGet(t *testing.T) {
	cache := newLRU[string, int](2)
	cache.Update("a", 1)
	cache.Update("b", 2)

	got, err := cache.Get("a")
	if err != nil {
		t.Fatalf("Get(a) unexpected error: %v", err)
	}
	if got != 1 {
		t.Fatalf("Get(a) = %d, want 1", got)
	}

	assertCacheOrder(t, &cache, []int{1, 2})
}

func TestLRUGetMovesItemToMostRecentlyUsed(t *testing.T) {
	cache := newLRU[string, int](3)
	cache.Update("a", 1)
	cache.Update("b", 2)
	cache.Update("c", 3)

	if _, err := cache.Get("a"); err != nil {
		t.Fatalf("Get(a) unexpected error: %v", err)
	}

	assertCacheOrder(t, &cache, []int{1, 3, 2})
	assertBoundaryPointers(t, &cache)
}

func TestLRUEvictsLeastRecentlyUsed(t *testing.T) {
	cache := newLRU[string, int](2)
	cache.Update("a", 1)
	cache.Update("b", 2)

	if _, err := cache.Get("a"); err != nil {
		t.Fatalf("Get(a) unexpected error: %v", err)
	}

	cache.Update("c", 3)

	if _, err := cache.Get("b"); err == nil {
		t.Fatal("Get(b) error = nil, want eviction error")
	}

	got, err := cache.Get("c")
	if err != nil {
		t.Fatalf("Get(c) unexpected error: %v", err)
	}
	if got != 3 {
		t.Fatalf("Get(c) = %d, want 3", got)
	}

	assertCacheOrder(t, &cache, []int{3, 1})
	assertBoundaryPointers(t, &cache)
}

func TestLRUUpdateExistingKeyOverwritesValueWithoutGrowing(t *testing.T) {
	cache := newLRU[string, int](2)
	cache.Update("a", 1)
	cache.Update("b", 2)

	cache.Update("a", 10)

	if cache.length != 2 {
		t.Fatalf("length = %d, want 2", cache.length)
	}

	got, err := cache.Get("a")
	if err != nil {
		t.Fatalf("Get(a) unexpected error: %v", err)
	}
	if got != 10 {
		t.Fatalf("Get(a) = %d, want 10", got)
	}

	assertCacheOrder(t, &cache, []int{10, 2})
	assertBoundaryPointers(t, &cache)
}

func TestLRUSingleElementPointersRemainValid(t *testing.T) {
	cache := newLRU[string, int](2)
	cache.Update("a", 1)

	assertCacheOrder(t, &cache, []int{1})
	assertBoundaryPointers(t, &cache)

	if _, err := cache.Get("a"); err != nil {
		t.Fatalf("Get(a) unexpected error: %v", err)
	}

	assertCacheOrder(t, &cache, []int{1})
	assertBoundaryPointers(t, &cache)
}

func TestLRUCapacityOneKeepsNewestItem(t *testing.T) {
	cache := newLRU[string, int](1)
	cache.Update("a", 1)
	cache.Update("b", 2)

	if _, err := cache.Get("a"); err == nil {
		t.Fatal("Get(a) error = nil, want eviction error")
	}

	got, err := cache.Get("b")
	if err != nil {
		t.Fatalf("Get(b) unexpected error: %v", err)
	}
	if got != 2 {
		t.Fatalf("Get(b) = %d, want 2", got)
	}

	cache.Update("b", 20)

	got, err = cache.Get("b")
	if err != nil {
		t.Fatalf("Get(b) after update unexpected error: %v", err)
	}
	if got != 20 {
		t.Fatalf("Get(b) after update = %d, want 20", got)
	}

	if cache.length != 1 {
		t.Fatalf("length = %d, want 1", cache.length)
	}

	assertCacheOrder(t, &cache, []int{20})
	assertBoundaryPointers(t, &cache)
}

func assertCacheOrder(t *testing.T, cache *LRU[string, int], want []int) {
	t.Helper()

	got := make([]int, 0, cache.length)
	for node := cache.head; node != nil; node = node.next {
		got = append(got, node.value)
	}

	if len(got) != len(want) {
		t.Fatalf("cache order len = %d, want %d; got %v", len(got), len(want), got)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cache order = %v, want %v", got, want)
		}
	}
}

func assertBoundaryPointers(t *testing.T, cache *LRU[string, int]) {
	t.Helper()

	if cache.length == 0 {
		if cache.head != nil || cache.tail != nil {
			t.Fatalf("empty cache must have nil head/tail, got head=%v tail=%v", cache.head, cache.tail)
		}
		return
	}

	if cache.head == nil || cache.tail == nil {
		t.Fatalf("non-empty cache must have head and tail, got head=%v tail=%v", cache.head, cache.tail)
	}
	if cache.head.prev != nil {
		t.Fatalf("head.prev = %v, want nil", cache.head.prev)
	}
	if cache.tail.next != nil {
		t.Fatalf("tail.next = %v, want nil", cache.tail.next)
	}
}
