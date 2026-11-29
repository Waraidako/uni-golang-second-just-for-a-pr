package main

import (
	"reflect"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	for _, size := range []int{-10, 0, 1, 8, 1000} {
		t.Run(testSizeName(size), func(t *testing.T) {
			elements := generateRandomElements(size)
			wantLen := size
			if wantLen < 0 {
				wantLen = 0
			}
			if len(elements) != wantLen {
				t.Fatalf("generateRandomElements(%d): len = %d, want %d", size, len(elements), wantLen)
			}
			for i, value := range elements {
				if value <= 0 {
					t.Fatalf("element %d = %d, want a positive integer", i, value)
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
		{"nil slice", nil, 0},
		{"empty slice", []int{}, 0},
		{"one element", []int{42}, 42},
		{"positive values", []int{3, 10, 5, 9}, 10},
		{"maximum at start", []int{100, 3, 2}, 100},
		{"maximum at end", []int{1, 2, 100}, 100},
		{"duplicate maximum", []int{7, 7, 1}, 7},
		{"all zeros", []int{0, 0, 0}, 0},
		{"negative values", []int{-8, -2, -15}, -2},
		{"mixed values", []int{-10, 0, 3, 2}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
	}{
		{"nil slice", nil},
		{"empty slice", []int{}},
		{"one element", []int{42}},
		{"fewer than eight elements", []int{4, 2, 9, 1, 3}},
		{"exactly eight elements", []int{8, 6, 5, 4, 3, 2, 1, 7}},
		{"nine elements with max in remainder", []int{1, 2, 3, 4, 5, 6, 7, 8, 99}},
		{"sixteen elements", []int{10, 1, 2, 3, 4, 5, 6, 7, 8, 9, 0, 11, 12, 13, 14, 15}},
		{"seventeen elements with max in remainder", []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 99}},
		{"only negative values", []int{-7, -3, -9}},
		{"only negative values in many chunks", []int{-17, -16, -15, -14, -13, -12, -11, -10, -9, -8, -7, -6, -5, -4, -3, -2, -1}},
		{"mixed values", []int{-1, 5, 0, -3, 6, 2, -8, 9, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := append([]int(nil), tt.data...)
			if got, want := maxChunks(tt.data), maximum(tt.data); got != want {
				t.Errorf("maxChunks(%v) = %d, want %d", tt.data, got, want)
			}
			if !reflect.DeepEqual(tt.data, original) && len(tt.data) != 0 {
				t.Errorf("maxChunks modified the input slice")
			}
		})
	}

	for size := 1; size <= 100; size++ {
		data := make([]int, size)
		for i := range data {
			data[i] = (i*37)%201 - 100
		}
		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("size %d: maxChunks = %d, maximum = %d", size, got, want)
		}
	}
}

func testSizeName(size int) string {
	if size < 0 {
		return "negative"
	}
	if size == 0 {
		return "zero"
	}
	if size == 1 {
		return "one"
	}
	if size == 8 {
		return "eight"
	}
	return "large"
}
