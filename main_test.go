package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Тест функции generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"Zero size", 0, 0},
		{"Small size", 1, 1},
		{"Medium size", 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.input)
			assert.Len(t, got, tt.want, "Длина результирующего массива отличается от ожидания")
		})
	}
}
func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{"Mixed numbers", []int{1, 5, 3, 9, 2}, 9},
		{"Single element", []int{42}, 42},
		{"All equal", []int{7, 7, 7, 7}, 7},
		{"Empty slice", []int{}, 0},
		{"Elements sorted in ascending order", []int{1, 2, 3}, 3},
		{"Elements sorted in descending order", []int{3, 2, 1}, 3},
		{"Large numbers", []int{1, 1000, 500, 10000}, 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.input); got != tt.expected {
				t.Errorf("maximum(%v) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}
