package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func LoadIdx() (idx map[int]int64) {
	data, _ := os.ReadFile(filepath.Join("2252964-hw2.idx"))
	json.Unmarshal(data, &idx)
	return idx
}

func ReadRand(f *os.File, lo, hi int64) (data []byte) {
	bufsize := lo - hi
	buf := make([]byte, bufsize)
	f.ReadAt(buf, hi)
	data = append(append(data, '['), buf...)
	data[len(data)-1] = ']'
	return data
}

func main() {
	var l, h float64
	idx := LoadIdx()
	f, _ := os.Open(filepath.Join("2252964-hw2.dat2"))
	defer f.Close()
	fmt.Println("Query range: [l, h] ")
	fmt.Scan(&l, &h)
	start := time.Now()
	lo, ok1 := idx[int(l)-1]
	hi, ok2 := idx[int(h)]
	if !ok1 || !ok2 {
		panic(fmt.Sprintf("%d or %d not found in index!", lo, hi))
	}

	data := ReadRand(f, lo, hi)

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
	fmt.Println("cnt & avg: ")
	fmt.Printf("%d ", cnt)
	for i := 0; i < 4; i++ {
		fmt.Printf("%.1f ", sum[i]/float64(cnt))
	}
	fmt.Println()
	fmt.Println(int(time.Since(start).Milliseconds()))
}
