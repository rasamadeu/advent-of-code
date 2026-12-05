package main

import (
	"fmt"
	"slices"
)

func part1(boxes []box, pairs orderedPairs) {
	kruskal := NewKruskal(len(boxes))
	for i := range 1000 {
		kruskal.union(pairs[i])
	}
	sizes := []int{}
	for _, val := range kruskal.trees {
		sizes = append(sizes, -len(val))
	}
	slices.Sort(sizes)
	fmt.Println("Solution: ", -sizes[0]*sizes[1]*sizes[2])
}

func part2(boxes []box, pairs orderedPairs) {
	kruskal := NewKruskal(len(boxes))
	i := 0
	// When we have only one tree, we finally got the tree built
	for len(kruskal.trees) != 1 {
		kruskal.union(pairs[i])
		i++
	}
	pair := pairs[i-1]
	fmt.Printf("Solution: %.f\n", boxes[pair.i].x*boxes[pair.j].x)
}

func main() {

	boxes := GetBoxes("./input.dat")
	pairs := GetOrderedPairs(boxes)
	part1(boxes, pairs)
	part2(boxes, pairs)
}
