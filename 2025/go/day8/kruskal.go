package main

// Implementation of Union-Find Kruskal algorithm
type kruskal struct {
	elems []int
	trees map[int][]int
}

func NewKruskal(n int) kruskal {
	elems := make([]int, n)
	trees := make(map[int][]int, n)
	for i := range n {
		elems[i] = i
		trees[i] = []int{i}
	}
	return kruskal{elems: elems, trees: trees}
}

func (k *kruskal) find(i int) int {
	return k.elems[i]
}

func (k *kruskal) union(p pair) {
	// If they belong to same subtree, do nothing
	treeI, treeJ := k.find(p.i), k.find(p.j)
	if treeI == treeJ {
		return
	}
	sizeI := len(k.trees[treeI])
	sizeJ := len(k.trees[treeJ])
	if sizeI < sizeJ {
		treeI, treeJ = treeJ, treeI
	}
	k.trees[treeI] = append(k.trees[treeI], k.trees[treeJ]...)
	for _, n := range k.trees[treeJ] {
		k.elems[n] = treeI
	}
	delete(k.trees, treeJ)
}
