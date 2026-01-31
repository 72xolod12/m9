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

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, size)
	for i := range data {

		data[i] = r.Intn(1_000_000_000) + 1
	}
	return data
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	parts := CHUNKS
	if len(data) < parts {
		parts = len(data)
	}

	chunkSize := len(data) / parts
	maxes := make([]int, parts)

	var wg sync.WaitGroup
	wg.Add(parts)

	for i := 0; i < parts; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == parts-1 {
			end = len(data)
		}

		slice := data[start:end]

		go func(idx int, s []int) {
			defer wg.Done()
			maxes[idx] = maximum(s)
		}(i, slice)
	}

	wg.Wait()
	return maximum(maxes)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", max, elapsed)
}
