package main

import (
	"reflect"
	"testing"
)

func TestBFS(t *testing.T) {
	tests := []struct {
		name string
		root *BinaryNode[int]
		want []int
	}{
		{
			name: "tree",
			root: tree,
			want: []int{20, 10, 50, 5, 15, 30, 100, 7, 29, 45},
		},
		{
			name: "tree2",
			root: tree2,
			want: []int{20, 10, 50, 5, 15, 30, 7, 29, 45, 21, 49},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bfs(tt.root)
			if got == nil {
				t.Fatalf("bfs(%s) returned nil", tt.name)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Fatalf("bfs(%s) = %v, want %v", tt.name, *got, tt.want)
			}
		})
	}
}

func TestBFSNil(t *testing.T) {
	if got := bfs(nil); got != nil {
		t.Fatalf("bfs(nil) = %v, want nil", *got)
	}
}
