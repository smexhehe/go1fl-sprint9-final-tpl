package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size == 0 {
		return []int{}
	}

	if size < 0 {
		return []int{}
	}

	arr := make([]int, size)

	for i := range arr {
		arr[i] = rand.Intn(SIZE) + 1
	}
	return arr
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	max := data[0]

	for _, v := range data {
		if v > max {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	maxData := make([]int, CHUNKS)
	var wg sync.WaitGroup

	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {

		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)
		go func(i, start, end int) {
			defer wg.Done()
			max := data[start]
			for _, v := range data[start:end] {
				if v > max {
					max = v
				}
			}
			maxData[i] = max
		}(i, start, end)
	}
	wg.Wait()
	return maximum(maxData)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	randomElements := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(randomElements)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)

	start = time.Now()
	max = maxChunks(randomElements)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed.Milliseconds())
}
