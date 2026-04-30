package main

import "fmt"

type BinaryNode[T any] struct {
	value T
	left  *BinaryNode[T]
	right *BinaryNode[T]
}

func bfs(head *BinaryNode[int]) *[]int {

	if head == nil {
		return nil
	}

	res := make([]int, 0)
	q := []*BinaryNode[int]{head}

	for len(q) != 0 {
		item := q[0]

		if item.left != nil {
			q = append(q, item.left)
		}
		if item.right != nil {
			q = append(q, item.right)
		}

		res = append(res, item.value)
		q[0] = nil
		q = q[1:]
	}
	return &res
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

	fmt.Println(bfs(tree))
	fmt.Println(bfs(tree2))

}
