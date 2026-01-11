package main

import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		size     int
		expected int
	}{
		{0, 0},
		{-5, 0},
		{1, 1},
		{5, 5},
		{100, 100},
	}

	for _, tt := range tests {
		result := generateRandomElements(tt.size)
		
		if len(result) != tt.expected {
			t.Errorf("generateRandomElements(%d) = длина %d; ожидалась %d", 
				tt.size, len(result), tt.expected)
		}

		if tt.size > 0 {
			for i, num := range result {
				if num <= 0 {
					t.Errorf("элемент [%d] = %d, не положительный", i, num)
				}
			}

			if len(result) >= 2 {
				allSame := true
				first := result[0]
				for i := 1; i < len(result); i++ {
					if result[i] != first {
						allSame = false
						break
					}
				}
				if allSame {
					t.Error("все элементы одинаковые")
				}
			}
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{[]int{}, 0},
		{[]int{42}, 42},
		{[]int{1, 2, 3, 4, 5}, 5},
		{[]int{-10, -5, -1, -3}, -1},
		{[]int{-5, 0, 5, -10, 10}, 10},
		{[]int{100, 1, 2, 3, 4}, 100},
		{[]int{1, 2, 100, 3, 4}, 100},
		{[]int{1, 2, 3, 4, 100}, 100},
		{[]int{5, 5, 5, 5, 5}, 5},
		{[]int{math.MaxInt - 2, math.MaxInt - 1, math.MaxInt}, math.MaxInt},
		{[]int{math.MaxInt}, math.MaxInt},
	}

	for _, tt := range tests {
		result := maximum(tt.input)
		if result != tt.expected {
			t.Errorf("maximum(%v) = %d; ожидалось %d", tt.input, result, tt.expected)
		}
	}
}