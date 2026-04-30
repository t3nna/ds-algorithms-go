package main

import "fmt"

type BinaryNode[T any] struct {
	value T
	left  *BinaryNode[T]
	right *BinaryNode[T]
}

func compare(a *BinaryNode[int], b *BinaryNode[int]) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}

	if a.value != b.value {
		return false
	}

	l := compare(a.left, b.left)
	r := compare(a.right, b.right)
	return l && r
}

func main() {
	fmt.Println(compare(tree2, tree))
	fmt.Println(compare(tree, tree))
}
