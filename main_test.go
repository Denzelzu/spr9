package main

// Пишите тесты в этом файле
import (
	"testing"
)

// Тест для функции генерации
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int // ожидаемая длина
	}{
		{"Normal size", 100, 100},
		{"Zero size", 0, 0},
		{"Negative size", -5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements() length = %v, want %v", len(got), tt.want)
			}
		})
	}
}

// Тест для функции поиска максимума (однопоточной)
func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"Sorted slice", []int{1, 2, 3, 4, 5}, 5},
		{"Unsorted slice", []int{10, 5, 8, 3, 12, 1}, 12},
		{"Single element", []int{42}, 42},
		{"Empty slice", []int{}, 0},
		{"All same", []int{7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Тест для функции поиска максимума (многопоточной)
// Мы проверяем, что она возвращает тот же результат, что и обычный поиск
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"Large slice", []int{10, 50, 100, 2, 999, 4, 20, 30, 40, 500, 60, 70, 80}, 999},
		{"Exact chunks", []int{1, 2, 3, 4, 5, 6, 7, 8}, 8},
		{"Empty slice", []int{}, 0},
		{"Less than chunks", []int{1, 5, 2}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Errorf("maxChunks() = %v, want %v", got, tt.want)
			}
		})
	}
}
