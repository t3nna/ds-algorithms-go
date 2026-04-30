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

	tree := &BinaryNode[int]{
		value: 20,
		left: &BinaryNode[int]{
			value: 10,
			left: &BinaryNode[int]{
				value: 5,
				right: &BinaryNode[int]{value: 7},
			},
			right: &BinaryNode[int]{value: 15},
		},
		right: &BinaryNode[int]{
			value: 50,
			left: &BinaryNode[int]{
				value: 30,
				left:  &BinaryNode[int]{value: 29},
				right: &BinaryNode[int]{value: 45},
			},
			right: &BinaryNode[int]{value: 100},
		},
	}

	// tree2 implementation
	tree2 := &BinaryNode[int]{
		value: 20,
		left: &BinaryNode[int]{
			value: 10,
			left: &BinaryNode[int]{
				value: 5,
				right: &BinaryNode[int]{value: 7},
			},
			right: &BinaryNode[int]{value: 15},
		},
		right: &BinaryNode[int]{
			value: 50,
			left: &BinaryNode[int]{
				value: 30,
				left: &BinaryNode[int]{
					value: 29,
					left:  &BinaryNode[int]{value: 21},
				},
				right: &BinaryNode[int]{
					value: 45,
					right: &BinaryNode[int]{value: 49},
				},
			},
		},
	}

	fmt.Println(dfs(tree, 45))
	fmt.Println(dfs(tree, 40))
	fmt.Println(dfs(tree, 29))
	fmt.Println(dfs(tree, 5))
	fmt.Println("========")
	fmt.Println(dfs(tree2, 5))

}
