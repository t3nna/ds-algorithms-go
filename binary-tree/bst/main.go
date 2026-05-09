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

func walkInsert(val int, node *Node[int]) {
	if val <= node.value {
		if node.left == nil {
			node.left = &Node[int]{value: val}
			return
		}
		walkInsert(val, node.left)
		return
	}

	if node.right == nil {
		node.right = &Node[int]{value: val}
		return
	}
	walkInsert(val, node.right)
}

func (b *Bst) Insert(val int) {
	walkInsert(val, &b.Node)
}

func newBst(root int) *Bst {
	return &Bst{
		Node[int]{value: root},
	}
}

func dfs(n *Node[int], res *[]int) {
	if n == nil {
		return
	}
	dfs(n.left, res)
	*res = append(*res, n.value)
	dfs(n.right, res)
}

func (b *Bst) Get() []int {
	res := make([]int, 0)

	dfs(&b.Node, &res)
	return res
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

	fmt.Println(b.Get())
}
