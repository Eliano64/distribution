package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func LoadData() (grades [][]float64, posMap []int64) {
	data, _ := os.ReadFile(filepath.Join("2252964-hw2.dat2"))
	depth := 0
	for pos, ch := range data {
		if ch == '[' && depth == 1 {
			depth++
			posMap = append(posMap, int64(pos))
		} else if ch == '[' {
			depth++
		} else if ch == ']' {
			depth--
		}
	}
	json.Unmarshal(data, &grades)
	return grades, posMap
}

func main() {
	now := time.Now()
	grades, posMap := LoadData()
	// if len(posMap) != len(grades) {
	// 	panic(fmt.Sprintf("length wrong! posMap: %d grades: %d", len(posMap), len(grades)))
	// }
	tree := make(map[int]int64)
	for pos, grade := range grades {
		if _, ok := tree[int(grade[1])]; ok {
			continue
		}
		tree[int(grade[1])] = posMap[pos]
	}
	b, _ := json.Marshal(tree)
	os.WriteFile(filepath.Join("2252964-hw2.idx"), b, 0644)
	over := time.Now()
	println(int((over.Sub(now)).Milliseconds()))
}
