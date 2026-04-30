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
	fmt.Println(compare(tree2, tree))
	fmt.Println(compare(tree, tree))

}
