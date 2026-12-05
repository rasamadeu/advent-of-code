package main

import "testing"

func TestGetClicks(t *testing.T) {
	tests := []struct {
		previous int
		move     int
		expected int
	}{
		{previous: 24, move: 37, expected: 0},
		{previous: 85, move: -37, expected: 0},
		{previous: 24, move: 227, expected: 2},
		{previous: 24, move: 88, expected: 1},
		{previous: 24, move: 76, expected: 1},
		{previous: 24, move: 176, expected: 2},
		{previous: 0, move: 300, expected: 3},
		{previous: 0, move: 200, expected: 2},
		{previous: 0, move: 100, expected: 1},
		{previous: 24, move: -76, expected: 1},
		{previous: 24, move: -124, expected: 2},
		{previous: 24, move: -134, expected: 2},
		{previous: 0, move: -300, expected: 3},
		{previous: 0, move: -200, expected: 2},
		{previous: 0, move: -100, expected: 1},
		{previous: 97, move: -97, expected: 1},
	}

	for _, test := range tests {
		if result := getClicks(test.previous, test.move); test.expected != result {
			t.Errorf("%d != getClicks(%d, %d) == %d",
				test.expected,
				test.previous,
				test.move,
				result,
			)
		}
	}

}
