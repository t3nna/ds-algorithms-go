package main

import "fmt"

type BinaryNode[T any] struct {
	value T
	left  *BinaryNode[T]
	right *BinaryNode[T]
}

func dfs(curr *BinaryNode[int], needle int) bool {
	if curr == nil {
		return false
	}

	if curr.value == needle {
		return true
	}

	if curr.value < needle {
		return dfs(curr.right, needle)
	}

	return dfs(curr.left, needle)

}

func main() {
	fmt.Println(dfs(tree, 45))
	fmt.Println(dfs(tree, 40))
	fmt.Println(dfs(tree, 29))
	fmt.Println(dfs(tree, 5))
	fmt.Println("========")
	fmt.Println(dfs(tree2, 5))
}
