package main

import "testing"

func TestCompare(t *testing.T) {
	tests := []struct {
		name string
		a    *BinaryNode[int]
		b    *BinaryNode[int]
		want bool
	}{
		{name: "same tree", a: tree, b: tree, want: true},
		{name: "different trees", a: tree, b: tree2, want: false},
		{name: "both nil", a: nil, b: nil, want: true},
		{name: "one nil", a: tree, b: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compare(tt.a, tt.b); got != tt.want {
				t.Fatalf("compare() = %v, want %v", got, tt.want)
			}
		})
	}
}
