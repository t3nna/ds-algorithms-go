package main

import (
	"errors"
	"fmt"
)

type MinHeap struct {
	Length int
	data   []int
}

func (h *MinHeap) Insert(value int) {
	h.data = append(h.data, value)
	h.Length++
	h.heapifyUp(h.Length - 1)
}

func (h *MinHeap) Delete() (int, error) {
	if h.Length == 0 {
		return 0, errors.New("heap has 0 elements")
	}

	out := h.data[0]
	h.Length--

	if h.Length == 0 {
		h.data = h.data[:0]
		return out, nil
	}

	h.data[0] = h.data[len(h.data)-1]
	h.data = h.data[:h.Length]
	h.heapifyDown(0)

	return out, nil
}

func (h *MinHeap) parent(idx int) int {
	return (idx - 1) / 2
}

func (h *MinHeap) leftChild(idx int) int {
	return idx*2 + 1
}
func (h *MinHeap) rightChild(idx int) int {
	return idx*2 + 2
}

func (h *MinHeap) heapifyUp(idx int) {
	if idx == 0 {
		return
	}

	parentIdx := h.parent(idx)
	parentVal := h.data[parentIdx]
	currVal := h.data[idx]

	if currVal < parentVal {
		h.data[parentIdx] = currVal
		h.data[idx] = parentVal
		h.heapifyUp(parentIdx)
	}

}

func (h *MinHeap) heapifyDown(idx int) {
	lChild := h.leftChild(idx)
	rChild := h.rightChild(idx)

	if idx >= h.Length || lChild >= h.Length {
		return
	}

	smallestChild := lChild
	if rChild < h.Length && h.data[rChild] < h.data[lChild] {
		smallestChild = rChild
	}

	if h.data[idx] <= h.data[smallestChild] {
		return
	}

	h.data[idx], h.data[smallestChild] = h.data[smallestChild], h.data[idx]
	h.heapifyDown(smallestChild)
}

func NewMinHeap() *MinHeap {
	return &MinHeap{
		Length: 0,
		data:   make([]int, 0, 100),
	}

}

func main() {
	h := NewMinHeap()

	h.Insert(3)
	h.Insert(30)
	h.Insert(6)
	h.Insert(1)
	h.Insert(2)

	fmt.Println(h.Delete())

}
