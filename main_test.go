package main

// Пишите тесты в этом файле
import "testing"

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "negative size", size: -5},
		{name: "zero size", size: 0},
		{name: "one size", size: 1},
		{name: "normal size", size: 66},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			expectedLen := tt.size
			if tt.size <= 0 {
				expectedLen = 0
			}

			if len(got) != expectedLen {
				t.Errorf("expected length %d, got %d", expectedLen, len(got))
			}

			for _, v := range got {
				if v < 1 || v >= SIZE+1 {
					t.Errorf("element %d, want in range [1, %d]", v, SIZE)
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
		{name: "nil data", data: nil, want: 0},
		{name: "empty data", data: []int{}, want: 0},
		{name: "one element", data: []int{23}, want: 23},
		{name: "first max", data: []int{100, 3, 5, 6, 7, 8, 7, 7, 5}, want: 100},
		{name: "last max", data: []int{3, 5, 6, 7, 8, 7, 7, 5, 100}, want: 100},
		{name: "regular", data: []int{3, 5, 6, 7, 8, 7, 7, 5, 4}, want: 8},
		{name: "equal", data: []int{3, 3, 3, 3, 3, 3, 3, 3, 3}, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maximum(tt.data)

			if got != tt.want {
				t.Errorf("maximum(%v) = %d; want %d", tt.data, got, tt.want)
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
		{name: "nil data", data: nil, want: 0},
		{name: "empty data", data: []int{}, want: 0},
		{name: "one element", data: []int{23}, want: 23},
		{name: "first max", data: []int{100, 3, 5, 6, 7, 8, 7, 7, 5}, want: 100},
		{name: "last max", data: []int{3, 5, 6, 7, 8, 7, 7, 5, 100}, want: 100},
		{name: "regular", data: []int{3, 5, 6, 7, 8, 7, 7, 5, 4}, want: 8},
		{name: "equal", data: []int{3, 3, 3, 3, 3, 3, 3, 3, 3}, want: 3},
		{name: "len(data) < CHUNKS", data: []int{3, 1, 9, 2, 4}, want: 9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.data)

			if got != tt.want {
				t.Errorf("maximum(%v) = %d; want %d", tt.data, got, tt.want)
			}
		})
	}
}
