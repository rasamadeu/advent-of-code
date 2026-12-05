package main

import "testing"

func BenchmarkSolution(b *testing.B) {
	for b.Loop() {
		main()
	}
}
