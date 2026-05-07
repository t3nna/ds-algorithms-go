package main

import (
	"fmt"
	"slices"
)

type WeightedAdjacencyList [][]Edge

type Edge struct {
	to     int
	weight int
}

func walk(graph WeightedAdjacencyList, curr int, needle int, seen []bool, path *[]int) bool {

	if seen[curr] {
		return false
	}

	*path = append(*path, curr)
	if curr == needle {
		return true
	}

	seen[curr] = true

	// Recursion
	// pre
	// recurse
	list := graph[curr]

	for _, edge := range list {

		if walk(graph, edge.to, needle, seen, path) {
			return true
		}

	}

	// post
	last := len(*path) - 1

	(*path)[last] = 0

	*path = (*path)[:last]

	return false

}

func dfs(graph WeightedAdjacencyList, source int, needle int) []int {

	seen := slices.Repeat([]bool{false}, len(graph))
	path := make([]int, 0)
	walk(graph, source, needle, seen, &path)

	return path
}

var graph = WeightedAdjacencyList{
	{{to: 1, weight: 7}, {to: 2, weight: 3}},
	{{to: 3, weight: 4}},
	{{to: 4, weight: 2}},
	{{to: 5, weight: 1}},
	{{to: 5, weight: 5}},
	{},
}

func main() {
	fmt.Println(dfs(graph, 0, 5))
	fmt.Println(dfs(graph, 2, 5))
	fmt.Println(dfs(graph, 5, 0))
}
