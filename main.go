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
	// ваш код здесь
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)

	src := rand.NewSource(time.Now().UnixNano())
	r := rand.New(src)

	for i := 0; i < size; i++ {
		data[i] = r.Intn(100_000_000)
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for i := 1; i < len(data); i++ {
		if data[i] > max {
			max = data[i]
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	if len(data) == 1 {
		return data[0]
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	var wg sync.WaitGroup
	maxValues := make([]int, CHUNKS)
	chunkSize := len(data) / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(chunkIndex, startIdx, endIdx int) {
			defer wg.Done()

			if startIdx >= endIdx {
				maxValues[chunkIndex] = 0
				return
			}

			maxVal := data[startIdx]
			for j := startIdx + 1; j < endIdx; j++ {
				if data[j] > maxVal {
					maxVal = data[j]
				}
			}

			maxValues[chunkIndex] = maxVal
		}(i, start, end)
	}

	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		fmt.Println("Error: Failed to generate data")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
