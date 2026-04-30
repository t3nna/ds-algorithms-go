package main

import "testing"

func TestDFS(t *testing.T) {
	tests := []struct {
		name   string
		root   *BinaryNode[int]
		needle int
		want   bool
	}{
		{name: "tree finds 45", root: tree, needle: 45, want: true},
		{name: "tree misses 40", root: tree, needle: 40, want: false},
		{name: "tree finds 5", root: tree, needle: 5, want: true},
		{name: "tree2 finds 21", root: tree2, needle: 21, want: true},
		{name: "tree2 misses 100", root: tree2, needle: 100, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := dfs(tt.root, tt.needle); got != tt.want {
				t.Fatalf("dfs(%d) = %v, want %v", tt.needle, got, tt.want)
			}
		})
	}
}
