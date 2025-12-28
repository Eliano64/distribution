package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:6666")
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	var id int
	fmt.Println("Query id: ")
	fmt.Scan(&id)

	var l, h float64
	fmt.Println("Query range: [l, h] ")
	fmt.Scan(&l, &h)
	start1 := time.Now()
	var len int
	conn.Write([]byte(fmt.Sprintf("%d\n", id)))
	buf := make([]byte, 1024)
	len, _ = conn.Read(buf)
	fmt.Printf("for id, responses: %s\n", buf[:len])
	// fmt.Printf("you say: %f %f\n", l, h)
	conn.Write([]byte(fmt.Sprintf("%f %f\n", l, h)))
	buf1 := make([]byte, 1024)
	len, _ = conn.Read(buf1)
	fmt.Printf("for range, responses: %s\n", buf1[:len])
	fmt.Printf("time cost in total: %d ms\n", int(time.Since(start1).Milliseconds()))
}
