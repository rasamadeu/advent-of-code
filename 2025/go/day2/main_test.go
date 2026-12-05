package main

import "testing"

//	func TestGetInvalidIDs(t *testing.T) {
//		tests := []struct {
//			low, high, expected int
//		}{
//			{low: 11, high: 22, expected: 2},
//			{low: 95, high: 115, expected: 1},
//			{low: 998, high: 1012, expected: 1},
//			{low: 1188511880, high: 1188511890, expected: 1},
//			{low: 222220, high: 222224, expected: 1},
//			{low: 1698522, high: 1698528, expected: 0},
//			{low: 446443, high: 446449, expected: 1},
//			{low: 38593856, high: 38593862, expected: 1},
//		}
//		for _, test := range tests {
//			if result, _ := getInvalidIDs(test.low, test.high); result != test.expected {
//				t.Errorf("%d != getInvalidIDs(%d, %d) == %d",
//					test.expected,
//					test.low,
//					test.high,
//					result,
//				)
//			}
//		}
//	}

func TestGetInvalidIDsPartTwo(t *testing.T) {
	tests := []struct {
		low, high, expected int
	}{
		{low: 11, high: 22, expected: 2},
		{low: 95, high: 115, expected: 2},
		{low: 998, high: 1012, expected: 2},
		{low: 1188511880, high: 1188511890, expected: 1},
		{low: 222220, high: 222224, expected: 1},
		{low: 1698522, high: 1698528, expected: 0},
		{low: 446443, high: 446449, expected: 1},
		{low: 38593856, high: 38593862, expected: 1},
		{low: 565653, high: 565659, expected: 1},
		{low: 824824821, high: 824824827, expected: 1},
		{low: 2121212118, high: 2121212124, expected: 1},
	}
	for _, test := range tests {
		if result, _ := getInvalidIDs(test.low, test.high); result != test.expected {
			t.Errorf("%d != getInvalidIDs(%d, %d) == %d",
				test.expected,
				test.low,
				test.high,
				result,
			)
		}
	}
}
