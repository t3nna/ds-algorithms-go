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

	fmt.Println(preOrderSearch(*tree))
	fmt.Println(preOrderSearch(*tree2))

}
