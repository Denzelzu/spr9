package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 // 100 миллионов элементов
	CHUNKS = 8           // Количество горутин
)

// generateRandomElements генерирует слайс случайных положительных целых чисел.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	// Инициализируем генератор случайных чисел (для Go версий < 1.20)
	// В новых версиях Go seed ставится автоматически, но для надежности оставим.
	rand.Seed(time.Now().UnixNano())

	data := make([]int, size)
	for i := 0; i < size; i++ {
		// Генерируем положительные числа. Intn возвращает неотрицательное число [0, n).
		// Используем достаточно большое число для разнообразия.
		data[i] = rand.Intn(1_000_000_000)
	}
	return data
}

// maximum находит максимальное число в слайсе (однопоточная версия).
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxVal := data[0]
	for _, v := range data {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// maxChunks находит максимальное число, используя горутины.
func maxChunks(data []int) int {
	length := len(data)
	if length == 0 {
		return 0
	}

	// Если элементов меньше чем чанков, нет смысла запускать горутины,
	// считаем в один поток.
	if length < CHUNKS {
		return maximum(data)
	}

	// Слайс для хранения результатов каждой горутины
	intermediateMaxes := make([]int, CHUNKS)
	var wg sync.WaitGroup

	// Вычисляем размер одного куска
	chunkSize := length / CHUNKS

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		// Вычисляем границы среза
		start := i * chunkSize
		end := start + chunkSize

		// Для последнего чанка захватываем все оставшиеся элементы,
		// на случай если SIZE не делится на CHUNKS нацело.
		if i == CHUNKS-1 {
			end = length
		}

		// Запускаем горутину
		go func(idx int, slicePart []int) {
			defer wg.Done()
			// Записываем результат работы горутины в промежуточный слайс
			intermediateMaxes[idx] = maximum(slicePart)
		}(i, data[start:end])
	}

	// Ждем завершения всех горутин
	wg.Wait()

	// Находим максимум среди промежуточных результатов
	return maximum(intermediateMaxes)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)
	fmt.Println("Генерация завершена.")
	fmt.Println("---")

	//  Однопоточный поиск
	fmt.Println("Ищем максимальное значение в один поток")
	startTime := time.Now()

	maxOneThread := maximum(data)

	durationOneThread := time.Since(startTime).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", maxOneThread, durationOneThread)

	fmt.Println("---")

	//  Многопоточный поиск
	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	startTime = time.Now()

	maxMultiThread := maxChunks(data)

	durationMultiThread := time.Since(startTime).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d µs\n", maxMultiThread, durationMultiThread)
}
