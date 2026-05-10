package main

import "fmt"

type Node[T comparable] struct {
	value T
	left  *Node[T]
	right *Node[T]
}

type Bst struct {
	root *Node[int]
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
	if b.root == nil {
		b.root = &Node[int]{value: val}
		return
	}

	walkInsert(val, b.root)
}

func newBst(root int) *Bst {
	return &Bst{
		root: &Node[int]{value: root},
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

	dfs(b.root, &res)
	return res
}

func walkFind(node *Node[int], needle int) *Node[int] {
	if node == nil {
		return nil
	}
	if node.value == needle {
		return node
	}
	if needle < node.value {
		return walkFind(node.left, needle)
	}

	if needle >= node.value {
		return walkFind(node.right, needle)
	}

	return nil
}
func (b *Bst) find(val int) *Node[int] {
	return walkFind(b.root, val)

}

func findMin(node *Node[int]) *Node[int] {
	if node.left == nil {
		return node
	}
	return findMin(node.left)

}

func walkDelete(node *Node[int], needle int) *Node[int] {
	if node == nil {
		return nil
	}

	if needle < node.value {
		node.left = walkDelete(node.left, needle)
	} else if needle > node.value {
		node.right = walkDelete(node.right, needle)
	} else {
		if node.left == nil {
			return node.right
		} else if node.right == nil {
			return node.left
		}

		// two children

		minNode := findMin(node.right)

		node.value = minNode.value

		node.right = walkDelete(node.right, minNode.value)
	}

	return node
}

func (b *Bst) Delete(val int) {
	b.root = walkDelete(b.root, val)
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
	b.Insert(11)
	b.Insert(1)

	fmt.Println(b.Get())

	b.Delete(20)

	fmt.Println(b.Get())
}
