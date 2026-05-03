package main

import (
	"reflect"
	"testing"
)

func TestMinHeapInsert(t *testing.T) {
	h := NewMinHeap()

	values := []int{3, 30, 6, 1, 2}
	for _, value := range values {
		h.Insert(value)
	}

	want := []int{1, 2, 6, 30, 3}
	if !reflect.DeepEqual(h.data, want) {
		t.Fatalf("heap data = %v, want %v", h.data, want)
	}

	if h.Length != len(values) {
		t.Fatalf("heap length = %d, want %d", h.Length, len(values))
	}
}

func TestMinHeapDeleteReturnsAscendingOrder(t *testing.T) {
	h := NewMinHeap()

	values := []int{9, 4, 7, 1, 3, 6, 2}
	for _, value := range values {
		h.Insert(value)
	}

	got := make([]int, 0, len(values))
	for range values {
		value, err := h.Delete()
		if err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}
		got = append(got, value)
	}

	want := []int{1, 2, 3, 4, 6, 7, 9}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("deleted values = %v, want %v", got, want)
	}

	if h.Length != 0 {
		t.Fatalf("heap length = %d, want 0", h.Length)
	}

	if len(h.data) != 0 {
		t.Fatalf("heap data len = %d, want 0", len(h.data))
	}
}

func TestMinHeapDeleteEmpty(t *testing.T) {
	h := NewMinHeap()

	if _, err := h.Delete(); err == nil {
		t.Fatal("Delete() error = nil, want error")
	}
}

func TestMinHeapDeleteWithOnlyLeftChild(t *testing.T) {
	h := &MinHeap{
		Length: 2,
		data:   []int{1, 2},
	}

	got, err := h.Delete()
	if err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	if got != 1 {
		t.Fatalf("Delete() = %d, want 1", got)
	}

	want := []int{2}
	if !reflect.DeepEqual(h.data, want) {
		t.Fatalf("heap data = %v, want %v", h.data, want)
	}

	if h.Length != 1 {
		t.Fatalf("heap length = %d, want 1", h.Length)
	}
}
