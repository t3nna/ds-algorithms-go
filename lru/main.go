package main

import "errors"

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
		l.length++
		l.prepend(node)
		l.trimCache()

		l.lookup[key] = node
		l.reverseLookup[node] = key
	} else {
		l.detach(node)
		l.prepend(node)
	}

}

func (l *LRU[K, V]) Get(key K) (V, error) {
	// check the cache for existence
	node, ok := l.lookup[key]
	if !ok {
		var zero V
		return zero, errors.New("no value")
	}

	l.detach(node)

	l.prepend(node)

	// return out the value found or undefined if no exist
	return node.value, nil
}

func (l *LRU[K, V]) detach(node *Node[V]) {
	if node.prev == nil {
		node.prev.next = node.next
	}
	if node.next == nil {
		node.next.prev = node.prev
	}

	if l.length == 1 {
		l.tail = nil
		l.head = nil
	}

	if l.head == node {
		l.head = l.head.next
	}
	if l.tail == node {
		l.tail = l.tail.prev
	}

	node.next = nil
	node.prev = nil

}

func (l *LRU[K, V]) prepend(node *Node[V]) {
	if l.head == nil {
		l.head = node
		l.tail = node
	}
	node.next = l.head
	l.head.prev = node
	l.head = node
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

}
