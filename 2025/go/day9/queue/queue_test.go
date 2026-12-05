package queue

import (
	"slices"
	"testing"
)

func TestQueue(t *testing.T) {
	q := New[int]()
	q.Pop()
	if slices.Compare([]int{}, q.ToList()) != 0 {
		t.Errorf("queue: %v", q.ToList())
	}
}
