package main

import (
	"cmp"
	"fmt"
)

type BTreeNode[T cmp.Ordered] struct {
	isLeaf   bool
	keys     []T
	children []*BTreeNode[T]
}

type BTree[T cmp.Ordered] struct {
	root *BTreeNode[T]
	t    int // Minimum degree
}

func NewBTree[T cmp.Ordered](t int) *BTree[T] {
	return &BTree[T]{t: t}
}

func (n *BTreeNode[T]) Search(key T) (*BTreeNode[T], int) {
	i := 0
	for i < len(n.keys) && key > n.keys[i] {
		i++
	}

	if i < len(n.keys) && key == n.keys[i] {
		return n, i
	}
	if n.isLeaf {
		return nil, -1
	}

	return n.children[i].Search(key)
}

func (tree *BTree[T]) Insert(key T) {
	if tree.root == nil {
		tree.root = &BTreeNode[T]{isLeaf: true, keys: []T{key}}
		return
	}

	// If root is full, tree grows in height
	if len(tree.root.keys) == 2*tree.t-1 {
		oldRoot := tree.root
		tree.root = &BTreeNode[T]{isLeaf: false}
		tree.root.children = append(tree.root.children, oldRoot)
		tree.splitChild(tree.root, 0, oldRoot)
		tree.insertNonFull(tree.root, key)
	} else {
		tree.insertNonFull(tree.root, key)
	}
}

func (tree *BTree[T]) insertNonFull(n *BTreeNode[T], key T) {
	i := len(n.keys) - 1

	if n.isLeaf {
		// Insert key into the sorted leaf node
		n.keys = append(n.keys, key) // Placeholder for size
		for i >= 0 && key < n.keys[i] {
			n.keys[i+1] = n.keys[i]
			i--
		}
		n.keys[i+1] = key
	} else {
		// Find the child which is going to have the new key
		for i >= 0 && key < n.keys[i] {
			i--
		}
		i++
		if len(n.children[i].keys) == 2*tree.t-1 {
			tree.splitChild(n, i, n.children[i])
			if key > n.keys[i] {
				i++
			}
		}
		tree.insertNonFull(n.children[i], key)
	}
}
func (tree *BTree[T]) splitChild(parent *BTreeNode[T], i int, fullNode *BTreeNode[T]) {
	t := tree.t
	// Create a new node to store (t-1) keys of fullNode
	newNode := &BTreeNode[T]{isLeaf: fullNode.isLeaf}

	// Move the last (t-1) keys of fullNode to newNode
	newNode.keys = append(newNode.keys, fullNode.keys[t:]...)

	// If not a leaf, move the last t children of fullNode to newNode
	if !fullNode.isLeaf {
		newNode.children = append(newNode.children, fullNode.children[t:]...)
		fullNode.children = fullNode.children[:t]
	}

	// Median key moves up to parent
	medianKey := fullNode.keys[t-1]
	fullNode.keys = fullNode.keys[:t-1]

	// Insert newNode into parent's children
	parent.children = append(parent.children, nil)
	copy(parent.children[i+2:], parent.children[i+1:])
	parent.children[i+1] = newNode

	// Insert median key into parent's keys
	parent.keys = append(parent.keys, medianKey) // grow size
	copy(parent.keys[i+1:], parent.keys[i:])
	parent.keys[i] = medianKey
}

func main() {
	b := NewBTree[int](4)
	b.Insert(20)
	b.Insert(30)
	b.Insert(40)
	b.Insert(50)
	b.Insert(60)
	b.Insert(70)
	b.Insert(80)
	b.Insert(81)
	b.Insert(84)
	b.Insert(84)
	b.Insert(90)

	fmt.Println(b.root.Search(90))
}
