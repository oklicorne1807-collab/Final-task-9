package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{
			name: "positive size",
			size: 10,
		},
		{
			name: "zero size",
			size: 0,
		},
		{
			name: "negative size",
			size: -5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			if tt.size <= 0 {
				if len(result) != 0 {
					t.Errorf("expected empty slice, got length %d", len(result))
				}
				return
			}

			if len(result) != tt.size {
				t.Errorf("expected length %d, got %d", tt.size, len(result))
			}

			for _, value := range result {
				if value < 1 {
					t.Errorf("expected value >= 1, got %d", value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		expected int
	}{
		{
			name:     "empty slice",
			elements: []int{},
			expected: 0,
		},
		{
			name:     "one element",
			elements: []int{7},
			expected: 7,
		},
		{
			name:     "several elements",
			elements: []int{1, 5, 3, 10, 2},
			expected: 10,
		},
		{
			name:     "same elements",
			elements: []int{4, 4, 4},
			expected: 4,
		},
		{
			name:     "maximum first",
			elements: []int{99, 1, 2, 3},
			expected: 99,
		},
		{
			name:     "maximum last",
			elements: []int{1, 2, 3, 99},
			expected: 99,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.elements)

			if result != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, result)
			}
		})
	}
}
