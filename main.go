package main

import (
	"fmt"
	"math"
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

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	elements := make([]int, size)

	for i := 0; i < size; i++ {
		elements[i] = rng.Intn(math.MaxInt-1) + 1
	}

	return elements
}

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxVal := data[0]

	for i := 1; i < len(data); i++ {
		if data[i] > maxVal {
			maxVal = data[i]
		}
	}

	return maxVal
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS

	remainder := len(data) % CHUNKS

	results := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		go func(chunkIndex int) {
			defer wg.Done()

			start := chunkIndex * chunkSize
			end := start + chunkSize

			if chunkIndex == CHUNKS - 1 && remainder > 0{
				end += remainder	
			}

			if start >= len(data) {
				results[chunkIndex] = 0
				return
			}

			chunkMax := data[start]

			for j := start + 1; j < end; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}

			results[chunkIndex] = chunkMax
		}(i)
	}

	wg.Wait()

	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)

	if len(data) == 0 {
		fmt.Println("Ошибка с генерацией")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	startSingle := time.Now()
	maxSingle := maximum(data)
	elapsedSingle := time.Since(startSingle)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxSingle, elapsedSingle.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	startMulti := time.Now()
	maxMulti := maxChunks(data)
	elapsedMulti := time.Since(startMulti)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxMulti, elapsedMulti.Microseconds())
}
