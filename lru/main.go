package main

import (
	"errors"
	"fmt"
)

type Node[T comparable] struct {
	value T
	next  *Node[T]
	prev  *Node[T]
}

func newNode[T comparable](val T) *Node[T] {
	return &Node[T]{
		value: val,
	}
}

type LRU[K comparable, V comparable] struct {
	length        int
	head          *Node[V]
	tail          *Node[V]
	lookup        map[K]*Node[V]
	reverseLookup map[*Node[V]]K
	cap           int
}

func newLRU[K comparable, V comparable](cap int) LRU[K, V] {
	return LRU[K, V]{
		length:        0,
		lookup:        make(map[K]*Node[V]),
		reverseLookup: make(map[*Node[V]]K),
		cap:           cap,
	}
}

func (l *LRU[K, V]) Update(key K, value V) {
	node, ok := l.lookup[key]
	if !ok {
		node = newNode[V](value)
		l.lookup[key] = node
		l.reverseLookup[node] = key
		l.length++
		l.prepend(node)
		l.trimCache()
	} else {
		node.value = value
		l.moveToFront(node)
	}
}

func (l *LRU[K, V]) Get(key K) (V, error) {
	node, ok := l.lookup[key]
	if !ok {
		var zero V
		return zero, errors.New("no value")
	}

	l.moveToFront(node)

	return node.value, nil
}

func (l *LRU[K, V]) detach(node *Node[V]) {
	if node == nil {
		return
	}

	if node.prev != nil {
		node.prev.next = node.next
	} else {
		l.head = node.next
	}

	if node.next != nil {
		node.next.prev = node.prev
	} else {
		l.tail = node.prev
	}

	node.next = nil
	node.prev = nil
}

func (l *LRU[K, V]) prepend(node *Node[V]) {
	if l.head == nil {
		l.head = node
		l.tail = node
		return
	}

	node.next = l.head
	l.head.prev = node
	l.head = node
}

func (l *LRU[K, V]) moveToFront(node *Node[V]) {
	if node == nil || l.head == node {
		return
	}

	l.detach(node)
	l.prepend(node)
}

func (l *LRU[K, V]) trimCache() {
	if l.length <= l.cap {
		return
	}

	tail := l.tail
	l.detach(tail)

	key, ok := l.reverseLookup[tail]
	if !ok {
		return
	}

	delete(l.lookup, key)
	delete(l.reverseLookup, tail)
	l.length--
}

func main() {
	cache := newLRU[string, int](3)
	cache.Update("a", 1)
	cache.Update("b", 2)

	value, err := cache.Get("a")
	fmt.Printf("Get a: value=%d err=%v\n", value, err)

	cache.Update("c", 3)

	_, err = cache.Get("b")
	fmt.Printf("Get b after eviction: err=%v\n", err)

	value, err = cache.Get("c")
	fmt.Printf("Get c: value=%d err=%v\n", value, err)

}
