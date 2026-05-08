package main

import "fmt"

type Node[T comparable] struct {
	value T
	left  *Node[T]
	right *Node[T]
}

type Bst struct {
	Node[int]
}

func walkInsert(val int, node *Node[int]) bool {
	if node == nil {
		return true
	}

	if val <= node.value {
		found := walkInsert(val, node.left)
		if found {
			node.left = &Node[int]{
				value: val,
			}
			return false
		}
	}

	if val > node.value {
		found := walkInsert(val, node.right)
		if found {
			node.right = &Node[int]{
				value: val,
			}
			return false
		}
	}
	return false
}

func (b *Bst) Insert(val int) {
	walkInsert(val, &b.Node)
}

func newBst(root int) *Bst {
	return &Bst{
		Node[int]{value: root},
	}
}

func dfs(n *Node[int]) {
	if n == nil {
		return
	}
	dfs(n.left)
	fmt.Println(n.value)
	dfs(n.right)
}

func main() {
	b := newBst(30)
	b.Insert(20)
	b.Insert(24)
	b.Insert(10)
	b.Insert(40)
	b.Insert(32)
	b.Insert(2)
	b.Insert(5)
	b.Insert(12)

	dfs(&b.Node)
}
