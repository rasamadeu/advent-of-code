package main

import "fmt"

type pos struct{ y, x int }
type present []pos
type tree struct {
	width, height int
	area          [][]bool
	// Map between present type and number of presents to be under area
	presentCount map[int]int
}

func (p present) Print() {
	for _, pos := range p {
		fmt.Printf("(%d, %d)\n", pos.y, pos.x)
	}
}

func (t tree) Print() {
	fmt.Printf("height: %d / width: %d\n", t.height, t.width)
	for k, v := range t.presentCount {
		fmt.Printf("Present: %d -> %d\n", k, v)
	}
}

func main() {
	presents, trees := getInput("test_input.dat")
	for i, present := range presents {
		fmt.Printf("Present %d:\n", i)
		present.Print()
	}
	for _, tree := range trees {
		tree.Print()
	}

}
