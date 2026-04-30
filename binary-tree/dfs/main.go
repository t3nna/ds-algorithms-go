package main

import "fmt"

type BinaryNode[T any] struct {
	value T
	left  *BinaryNode[T]
	right *BinaryNode[T]
}

func walk(curr *BinaryNode[int], path *[]int) *[]int {
	if curr == nil {
		return path
	}
	*path = append(*path, curr.value)
	walk(curr.left, path)
	walk(curr.right, path)

	return path
}

func preOrderSearch(head BinaryNode[int]) *[]int {
	t := make([]int, 0)
	return walk(&head, &t)
}

func main() {
	fmt.Println(preOrderSearch(*tree))
	fmt.Println(preOrderSearch(*tree2))
}
