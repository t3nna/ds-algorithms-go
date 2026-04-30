package main

import (
	"reflect"
	"testing"
)

func TestPreOrderSearch(t *testing.T) {
	tests := []struct {
		name string
		root *BinaryNode[int]
		want []int
	}{
		{
			name: "tree",
			root: tree,
			want: []int{20, 10, 5, 7, 15, 50, 30, 29, 45, 100},
		},
		{
			name: "tree2",
			root: tree2,
			want: []int{20, 10, 5, 7, 15, 50, 30, 29, 21, 45, 49},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := preOrderSearch(*tt.root)
			if got == nil {
				t.Fatalf("preOrderSearch(%s) returned nil", tt.name)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Fatalf("preOrderSearch(%s) = %v, want %v", tt.name, *got, tt.want)
			}
		})
	}
}
