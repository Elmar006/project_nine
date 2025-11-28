package main

import (
	"testing"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	size := 1000000
	count := generateRandomElements(size)
	if len(count) != size {
		t.Errorf("Error: expected length %d, received %d", size, len(count))
	}
	if generateCount := generateRandomElements(0); generateCount != nil {
		t.Error("An empty slice was expected")
	}
}

func TestMaximum(t *testing.T) {
	number := []struct {
		data   []int
		expect int
	}{
		{
			data:   []int{478, 1482, 992, 24, 526, 1312, 44, 5, 606, 152},
			expect: 1482,
		},
		{
			data:   []int{500},
			expect: 500,
		},
		{
			data:   []int{},
			expect: 0,
		},
		{
			data:   []int{100, 100, 100, 100, 100, 100},
			expect: 100,
		},
		{
			data:   []int{-20, 20},
			expect: 20,
		},
	}

	for _, count := range number {
		result := maximum(count.data)

		if result != count.expect {
			t.Errorf("Error: expected maximum %d, but got %d", count.expect, result)
		}
	}
}
