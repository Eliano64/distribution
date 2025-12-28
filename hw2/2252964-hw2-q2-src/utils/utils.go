package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func loadGrades() [][]float64 {
	data, _ := os.ReadFile(filepath.Join("..", "2252964-hw2-q1-run", "2252964-hw2.dat1"))
	var grades [][]float64
	json.Unmarshal(data, &grades)
	return grades
}

func search(grades [][]float64, id int) (res string) {
	for _, grade := range grades {
		if grade[0] == float64(id) {
			res = fmt.Sprintf("%.1f %.1f %.1f", grade[2], grade[3], grade[4])
			return res
		}
	}
	res = "Not Found!"
	return res
}

func SearchGradeById(id int) (res string) {
	grades := loadGrades()
	//start := time.Now()
	res = search(grades, id)
	//res = fmt.Sprintf("%s %d", res1, int(time.Since(start).Milliseconds()))
	return res
}

func loadIdx() (idx map[int]int64) {
	data, _ := os.ReadFile(filepath.Join("..", "2252964-hw2-q1-run", "2252964-hw2.idx"))
	json.Unmarshal(data, &idx)
	return idx
}

func readRand(f *os.File, lo, hi int64) (data []byte) {
	bufsize := lo - hi
	buf := make([]byte, bufsize)
	f.ReadAt(buf, hi)
	data = append(append(data, '['), buf...)
	data[len(data)-1] = ']'
	return data
}

func SearchGradeByRange(l, h float64) (res string) {
	idx := loadIdx()
	f, _ := os.Open(filepath.Join("..", "2252964-hw2-q1-run", "2252964-hw2.dat2"))
	defer f.Close()
	//start := time.Now()
	lo, ok1 := idx[int(l)-1]
	hi, ok2 := idx[int(h)]
	if !ok1 || !ok2 {
		panic(fmt.Sprintf("%d or %d not found in index!", lo, hi))
	}

	data := readRand(f, lo, hi)

	var grades [][]float64
	json.Unmarshal(data, &grades)
	var cnt int
	var sum [4]float64
	for _, grade := range grades {
		if grade[1] >= l && grade[1] <= h {
			cnt++
			for i := 1; i < 5; i++ {
				sum[i-1] += grade[i]
			}
		}
	}
	res = fmt.Sprintf("%d ", cnt)
	for i := 0; i < 4; i++ {
		res += fmt.Sprintf("%.1f ", sum[i]/float64(cnt))
	}
	//res += fmt.Sprintf("%d", int(time.Since(start).Milliseconds()))
	return res
}
