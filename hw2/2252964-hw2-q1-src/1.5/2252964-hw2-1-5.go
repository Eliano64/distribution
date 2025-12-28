package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func LoadGrades() [][]float64 {
	data, _ := os.ReadFile(filepath.Join("2252964-hw2.dat1"))
	var grades [][]float64
	json.Unmarshal(data, &grades)
	return grades
}

func Search(grades [][]float64, id int) {
	for _, grade := range grades {
		if grade[0] == float64(id) {
			fmt.Println("grades: ")
			fmt.Println(grade[2:])
			return
		}
	}
	fmt.Println("Not Found!")
}

func main() {
	grades := LoadGrades()
	var id int
	fmt.Println("Query id: ")
	fmt.Scan(&id)
	start := time.Now()
	Search(grades, id)
	over := time.Now()
	fmt.Println(int(over.Sub(start).Milliseconds()))
}
