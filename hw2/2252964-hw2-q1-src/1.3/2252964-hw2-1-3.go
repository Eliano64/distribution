package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func mergeSort[T any](arr []T, less func(a, b T) bool) []T {
	if len(arr) <= 1 {
		return arr
	}
	mid := len(arr) / 2
	left := mergeSort(arr[:mid], less)
	right := mergeSort(arr[mid:], less)
	return merge(left, right, less)
}

func merge[T any](left, right []T, less func(a, b T) bool) []T {
	result := make([]T, 0, len(left)+len(right))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if less(left[i], right[j]) {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func main() {
	now := time.Now()
	data, _ := os.ReadFile(filepath.Join("2252964-hw2.txt"))
	var grades [][]float64
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		var grade []float64
		for _, part := range parts {
			if part == "" {
				continue
			}
			t, _ := strconv.ParseFloat(part, 64)
			grade = append(grade, t)
		}
		grades = append(grades, grade)
	}
	// merge sort
	grades = mergeSort(grades, func(a, b []float64) bool {
		if a[1] != b[1] {
			return a[1] > b[1]
		}
		return a[0] < b[0]
	})
	// transform
	b, _ := json.Marshal(grades)
	os.WriteFile(filepath.Join("2252964-hw2.dat2"), b, 0644)
	over := time.Now()
	println(int((over.Sub(now)).Milliseconds()))
}
