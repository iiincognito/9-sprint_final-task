package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 1_000_000
	CHUNKS = 8
)

var (
	wg = &sync.WaitGroup{}
	mu = &sync.Mutex{}
)

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	if size < CHUNKS {
		return []int{}
	}
	arr := make([]int, size)
	for i := 0; i < size; i++ {
		arr[i] = rand.Intn(SIZE)
	}
	return arr
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	switch len(data) {
	case 0:
		return 0
	case 1:
		return data[0]
	}
	maxNum := data[0]
	for i := 0; i < len(data); i++ {
		if data[i] > maxNum {
			maxNum = data[i]
		}
	}
	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	arrMax := make([]int, CHUNKS)
	switch len(data) {
	case 0:
		return 0
	case 1:
		return data[0]
	}
	for i := 0; i < CHUNKS; i++ {
		start := 0
		end := 0
		if len(data)%CHUNKS != 0 && i == 7 { // ДАННАЯ ПРОВЕРКА БЫЛА СДЕЛАННА ДОПОМ ДЛЯ ТЕСТОВ, ЧТОБЫ МОЖНО БЫЛО ТЕСТИТЬ НЕ ТОЛЬКО КРАТНЫЕ 8
			lenn := len(data) / CHUNKS
			start = i * lenn
			end = len(data) - 1
		} else {
			lenn := len(data) / CHUNKS
			start = i * lenn
			end = start + lenn
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			arrSlc := data[start:end]
			res := maximum(arrSlc)
			mu.Lock()
			arrMax[i] = res
			mu.Unlock()
		}()
	}
	wg.Wait()
	return maximum(arrMax)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	slc := generateRandomElements(SIZE)
	fmt.Println("")
	fmt.Println("Ищем максимальное значение в один поток")
	tim := time.Now()
	res := maximum(slc)
	elapsed := time.Since(tim)
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", res, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	fmt.Println("")
	tim = time.Now()
	res = maxChunks(slc)
	elapsed = time.Since(tim)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", res, elapsed.Microseconds())

}
