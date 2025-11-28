package main

import (
	. "fmt"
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
	if size == 0 {
		Println("Error size cannot be equal to zero")
		return nil
	}
	result := make([]int, size)

	for i := 0; i < size; i++ {
		result[i] = rand.Intn(SIZE)
	}

	return result
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		Println("slice length Error")
		return 0
	}

	if len(data) == 1 {
		return data[0]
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
	if len(data) == 0 {
		Println("slice length Error")
		return 0
	}
	if len(data) == 1 {
		return data[0]
	}

	chunkSize := len(data) / CHUNKS
	result := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		go func(chunkIndex int) {
			defer wg.Done()

			start := chunkIndex * chunkSize
			end := start + chunkSize
			if chunkIndex == CHUNKS-1 {
				end = len(data)
			}

			chunkMax := data[start]
			for j := start; j < end; j++ {
				if data[j] > chunkMax {
					chunkMax = data[j]
				}
			}
			result[chunkIndex] = chunkMax
		}(i)
	}
	wg.Wait()
	return maximum(result)
}

func main() {
	Printf("Генерируем %d целых чисел\n", SIZE)
	// ваш код здесь
	genCountTime := time.Now()
	genCount := generateRandomElements(SIZE)
	genTimerResult := time.Since(genCountTime)
	Printf("Генерация числа заняло: %d ms\n", genTimerResult.Microseconds())

	Println("\nИщем максимальное значение в один поток")
	// ваш код здесь
	singTime := time.Now()
	maxSingle := maximum(genCount)
	singTimeResult := time.Since(singTime)
	Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxSingle, singTimeResult.Microseconds())

	Printf("\nИщем максимальное значение в %d потоков\n", CHUNKS)
	// ваш код здесь
	timeMulti := time.Now()
	maxMulti := maxChunks(genCount)
	timeMultiResult := time.Since(timeMulti)
	Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", maxMulti, timeMultiResult.Microseconds())

	// ПО ТЗ не понял нужно ли сравнивать результаты, но я на всякий случай сравнил
	Printf("\n\nСравнение резульатов:\n")
	Printf("Однопоточный результат: %d ms\n", singTimeResult.Microseconds())
	Printf("Многопоточный резултат: %d ms\n", timeMultiResult.Microseconds())
	Printf("Разница в %.2f раз.\n", float64(singTimeResult.Microseconds())/float64(timeMultiResult.Microseconds()))
}
