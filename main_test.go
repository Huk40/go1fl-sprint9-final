package main

import (
	"testing"
)

func TestGenerateRandomElementsZeroSize(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("expected length 0, got %d", len(result))
	}

}
func TestGenerateRandomElementsNegativeSize(t *testing.T) {
	result := generateRandomElements(-5)
	if len(result) != 0 {
		t.Errorf("expected length 0, got %d", len(result))
	}
}
func TestGenerateRandomElementsPositiveSize(t *testing.T) {
	result := generateRandomElements(10)
	if len(result) != 10 {
		t.Errorf("expected length 10, got %d", len(result))
	}
	for i, value := range result {
		if value <= 0 {
			t.Errorf("expected positive number at index %d, got %d", i, value)
		}
	}
}
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "one element",
			data:     []int{7},
			expected: 7,
		},
		{
			name:     "max in end",
			data:     []int{1, 2, 9},
			expected: 9,
		},
		{
			name:     "max in start",
			data:     []int{9, 2, 1},
			expected: 9,
		},
		{
			name:     "max in middle",
			data:     []int{4, 8, 1},
			expected: 8,
		},
		{
			name:     "equal",
			data:     []int{6, 6, 6},
			expected: 6,
		},
	}
	for _, test := range tests {
		result := maximum(test.data)

		if result != test.expected {
			t.Errorf("%s: expected %d, got %d", test.name, test.expected, result)
		}
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{
			name:     "empty slice",
			data:     []int{},
			expected: 0,
		},
		{
			name:     "one element",
			data:     []int{7},
			expected: 7,
		},
		{
			name:     "less than chunks",
			data:     []int{3, 10, 2},
			expected: 10,
		},
		{
			name:     "max in end",
			data:     []int{1, 2, 9},
			expected: 9,
		},
		{
			name:     "max in start",
			data:     []int{9, 2, 1},
			expected: 9,
		},
		{
			name:     "max in middle",
			data:     []int{4, 8, 1},
			expected: 8,
		},
		{
			name:     "equal",
			data:     []int{6, 6, 6},
			expected: 6,
		},
		{
			name:     "not divisible by chunks",
			data:     []int{1, 3, 5, 7, 9, 11, 13, 15, 17, 19},
			expected: 19,
		},
	}

	for _, test := range tests {
		result := maxChunks(test.data)

		if result != test.expected {
			t.Errorf("%s: expected %d, got %d", test.name, test.expected, result)
		}
	}
}
