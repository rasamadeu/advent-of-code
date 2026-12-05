package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
)

const (
	empty    = '.'
	source   = 'S'
	splitter = '^'
)

type manifold struct {
	source    int
	splitters map[int]map[int]struct{}
}

func orderMapKeys[T cmp.Ordered, E any](m map[T]E) []T {
	ordered := make([]T, 0, len(m))
	for k := range m {
		ordered = append(ordered, k)
	}
	slices.Sort(ordered)
	return ordered
}

func NewManifold(scanner *bufio.Scanner) manifold {
	mf := manifold{}
	// Get Source
	scanner.Scan()
	line := scanner.Text()
	for i := range line {
		if line[i] == source {
			mf.source = i
			break
		}
	}
	// Get Splitters. We have a map that assigns to each level its own
	// splitter positions
	i := 0
	mf.splitters = make(map[int]map[int]struct{}, 0)
	for scanner.Scan() {
		line := scanner.Text()
		mf.splitters[i] = make(map[int]struct{}, 0)
		for j := range line {
			if line[j] == splitter {
				mf.splitters[i][j] = struct{}{}
			}
		}
		i++
	}
	return mf
}

func (mf *manifold) CountSplitsAndTimelines() (count int, timelines int) {
	// Stores the x position of the beams
	// It starts with the source position
	beams := map[int]int{mf.source: 1}
	count = 0
	for i := 0; i < len(mf.splitters); i++ {
		currentSplitters := mf.splitters[i]
		splitBeams := map[int]int{}
		unsplitBeams := map[int]int{}
		splits := 0
		for pos, val := range beams {
			if _, ok := currentSplitters[pos]; !ok {
				unsplitBeams[pos] = val
				continue
			}
			splitBeams[pos-1] += val
			splitBeams[pos+1] += val
			splits++
		}
		if splits != 0 {
			count += splits
			beams = splitBeams
			for k, v := range unsplitBeams {
				beams[k] += v
			}
		}
	}
	for _, v := range beams {
		timelines += v
	}
	return
}

func (mf *manifold) String() string {
	str := fmt.Sprintf("source: %d\nsplitters:\n", mf.source)
	for i := range len(mf.splitters) {
		str += fmt.Sprintf("\t%d: %v\n", i, mf.splitters[i])
	}
	return str
}

func main() {

	file, _ := os.Open("./input.dat")
	scanner := bufio.NewScanner(file)
	manifold := NewManifold(scanner)
	splits, timelines := manifold.CountSplitsAndTimelines()
	fmt.Printf("Number of Splits: %d\nTimelines: %d\n", splits, timelines)
}
