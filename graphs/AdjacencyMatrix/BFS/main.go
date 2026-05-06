package main

import (
	"fmt"
	"slices"
)

type WeightedAdjacencyMatrix [][]int

func bfs(graph WeightedAdjacencyMatrix, source int, needle int) []int {
	// TODO: Implement BFS for an adjacency matrix.
	// Return the path from source to needle, or nil if no path exists.

	seen := make([]bool, len(graph))
	prev := slices.Repeat([]int{-1}, len(graph))

	seen[source] = true

	q := []int{source}

	for len(q) != 0 {
		curr := q[0]
		q[0] = 0
		q = q[1:]
		if curr == needle {
			break
		}
		adjs := graph[curr]

		for i, val := range adjs {
			if val == 0 {
				continue
			}
			if seen[i] {
				continue
			}

			seen[i] = true
			prev[i] = curr
			q = append(q, i)
		}

	}

	if prev[needle] == -1 {
		return make([]int, 0)
	}
	// build it backwards

	curr := needle

	out := make([]int, 0)

	for prev[curr] != -1 {
		out = append(out, curr)
		curr = prev[curr]
	}

	res := []int{source}
	slices.Reverse(out)
	res = append(res, out...)

	return res
}

var graph = WeightedAdjacencyMatrix{
	{0, 1, 0, 0, 0, 0},
	{1, 0, 1, 1, 0, 0},
	{0, 1, 0, 0, 0, 0},
	{0, 1, 0, 0, 1, 1},
	{0, 0, 0, 1, 0, 0},
	{0, 0, 0, 1, 0, 0},
}

func main() {
	fmt.Println(bfs(graph, 0, 5))
	fmt.Println(bfs(graph, 2, 4))
	fmt.Println(bfs(graph, 4, 0))
}
