package main

// Пишите тесты в этом файле
import (
	"math"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"size 1", 1},
		{"size 10", 10},
		{"size 100", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)
			if len(result) != tt.size {
				t.Errorf("длина = %d, ожидается %d", len(result), tt.size)
			}
		})
	}

	t.Run("positive numbers", func(t *testing.T) {
		data := generateRandomElements(1000)
		for i, num := range data {
			if num < 0 {
				t.Errorf("отрицательное число %d на позиции %d", num, i)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{5}, 5},
		{"all equal", []int{3, 3, 3, 3}, 3},
		{"ascending", []int{1, 2, 3, 4, 5}, 5},
		{"descending", []int{5, 4, 3, 2, 1}, 5},
		{"random order", []int{3, 7, 2, 9, 1}, 9},
		{"negative numbers", []int{-5, -1, -10, -3}, -1},
		{"mixed numbers", []int{-5, 0, 10, -3, 7}, 10},
		{"with max int32", []int{1, math.MaxInt32, 100}, math.MaxInt32},
		{"with max int64", []int{1, math.MaxInt64, 100}, math.MaxInt64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)
			if result != tt.expected {
				t.Errorf("получено %d, ожидается %d", result, tt.expected)
			}
		})
	}
}
