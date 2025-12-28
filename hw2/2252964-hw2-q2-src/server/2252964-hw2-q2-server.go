package main

import (
	"bufio"
	"hw2/2252964-hw2-q2-src/utils"
	"net"
	"strconv"
	"strings"
)

func main() {
	server, err := net.Listen("tcp", "localhost:6666")
	if err != nil {
		panic(err)
	}
	defer server.Close()
	for {
		conn, err := server.Accept()
		if err != nil {
			panic(err)
		}
		go func() {
			r := bufio.NewReader(conn)

			line, _ := r.ReadString('\n')
			idStr := strings.TrimSpace(line)
			id, _ := strconv.Atoi(idStr)

			res1 := utils.SearchGradeById(id)
			conn.Write([]byte(res1))

			line2, _ := r.ReadString('\n')
			parts := strings.Split(strings.TrimSpace(line2), " ")
			l, _ := strconv.ParseFloat(parts[0], 64)
			h, _ := strconv.ParseFloat(parts[1], 64)

			res2 := utils.SearchGradeByRange(l, h)
			conn.Write([]byte(res2))
			conn.Close()
		}()
	}
}
