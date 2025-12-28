package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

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

	b, _ := json.Marshal(grades)
	os.WriteFile(filepath.Join("2252964-hw2.dat1"), b, 0644)
	over := time.Now()
	println(int((over.Sub(now)).Milliseconds()))
}
