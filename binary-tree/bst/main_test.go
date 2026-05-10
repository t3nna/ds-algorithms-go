package main

import (
	"reflect"
	"testing"
)

func buildTree(values ...int) *Bst {
	if len(values) == 0 {
		return &Bst{}
	}

	tree := newBst(values[0])
	for _, value := range values[1:] {
		tree.Insert(value)
	}

	return tree
}

func TestDeleteRootWithTwoChildren(t *testing.T) {
	tree := buildTree(30, 20, 24, 10, 40, 32, 2, 5, 12, 11, 1)

	tree.Delete(30)

	want := []int{1, 2, 5, 10, 11, 12, 20, 24, 32, 40}
	if !reflect.DeepEqual(tree.Get(), want) {
		t.Fatalf("Delete(30) = %v, want %v", tree.Get(), want)
	}
}

func TestDeleteLeaf(t *testing.T) {
	tree := buildTree(10, 5, 15)

	tree.Delete(5)

	want := []int{10, 15}
	if !reflect.DeepEqual(tree.Get(), want) {
		t.Fatalf("Delete(5) = %v, want %v", tree.Get(), want)
	}
}

func TestDeleteOnlyNode(t *testing.T) {
	tree := newBst(10)

	tree.Delete(10)

	if got := tree.Get(); len(got) != 0 {
		t.Fatalf("Delete(10) left tree as %v, want empty tree", got)
	}
}
