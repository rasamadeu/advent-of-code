package main

import "testing"

func TestGetVoltage(t *testing.T) {
	tests := []struct {
		bank     string
		digits   int
		expected int
	}{
		{bank: "987654321111111", digits: 2, expected: 98},
		{bank: "811111111111119", digits: 2, expected: 89},
		{bank: "234234234234278", digits: 2, expected: 78},
		{bank: "818181911112111", digits: 2, expected: 92},
		{bank: "987654321111111", digits: 12, expected: 987654321111},
		{bank: "811111111111119", digits: 12, expected: 811111111119},
		{bank: "234234234234278", digits: 12, expected: 434234234278},
		{bank: "818181911112111", digits: 12, expected: 888911112111},
	}
	for _, test := range tests {
		if result := getVoltage(test.bank, test.digits); result != test.expected {
			t.Errorf("%d != getVoltage(%s, %d) == %d",
				test.expected,
				test.bank,
				test.digits,
				result,
			)
		}
	}
}
