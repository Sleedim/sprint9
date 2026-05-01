package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "zero size", size: 0},
		{name: "negative size", size: -10},
		{name: "one element", size: 1},
		{name: "many elements", size: 100},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := generateRandomElements(test.size)

			expectedLength := test.size
			if expectedLength < 0 {
				expectedLength = 0
			}

			if len(data) != expectedLength {
				t.Fatalf("expected length %d, got %d", expectedLength, len(data))
			}

			for _, value := range data {
				if value <= 0 {
					t.Fatalf("expected positive value, got %d", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty slice", data: []int{}, want: 0},
		{name: "nil slice", data: nil, want: 0},
		{name: "one element", data: []int{7}, want: 7},
		{name: "several elements", data: []int{1, 9, 3, 6, 2}, want: 9},
		{name: "maximum at beginning", data: []int{10, 2, 3}, want: 10},
		{name: "maximum at end", data: []int{1, 2, 10}, want: 10},
		{name: "equal elements", data: []int{5, 5, 5}, want: 5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maximum(test.data)
			if got != test.want {
				t.Fatalf("expected %d, got %d", test.want, got)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "empty slice", data: []int{}, want: 0},
		{name: "nil slice", data: nil, want: 0},
		{name: "one element", data: []int{4}, want: 4},
		{name: "less than chunks", data: []int{1, 8, 3}, want: 8},
		{name: "exact chunks", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "not divisible by chunks", data: []int{3, 1, 4, 1, 5, 9, 2, 6, 10, 8}, want: 10},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := maxChunks(test.data)
			if got != test.want {
				t.Fatalf("expected %d, got %d", test.want, got)
			}
		})
	}
}
