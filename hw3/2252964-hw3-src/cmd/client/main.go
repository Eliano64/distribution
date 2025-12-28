package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"hw3/2252964-hw3-src/internal/protocol"
	"hw3/2252964-hw3-src/internal/storage"
	"io"
	"math/rand"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func main() {
	var (
		nNodes    = flag.Int("n", 3, "total nodes")
		tcpBase   = flag.Int("tcp_base", 7000, "tcp base port")
		filePath  = flag.String("file", "2252964-hw2.dat1", "input file path")
		blockSize = flag.Int("block_kb", 1024, "block size KB")
	)
	flag.Parse()

	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	in := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("请选择操作：1=插入数据 2=查询学号 3=查看成员 4=节点离开 0=退出")
		fmt.Print("> ")
		line, _ := in.ReadString('\n')
		line = strings.TrimSpace(line)
		switch line {
		case "1":
			if err := doInsert(*filePath, *nNodes, *tcpBase, *blockSize*1024, rnd); err != nil {
				fmt.Printf("插入失败：%s\n", err)
			}
		case "2":
			fmt.Print("请输入学号（int）：")
			idLine, _ := in.ReadString('\n')
			idLine = strings.TrimSpace(idLine)
			id, err := strconv.Atoi(idLine)
			if err != nil {
				fmt.Println("学号格式错误")
				continue
			}
			if err := doQuery(id, *nNodes, *tcpBase); err != nil {
				fmt.Printf("查询失败：%s\n", err)
			}
		case "3":
			if err := doMembers(*nNodes, *tcpBase); err != nil {
				fmt.Printf("获取成员失败：%s\n", err)
			}
		case "4":
			fmt.Print("请输入要离开的节点编号（int）：")
			nLine, _ := in.ReadString('\n')
			nLine = strings.TrimSpace(nLine)
			nodeID, err := strconv.Atoi(nLine)
			if err != nil {
				fmt.Println("节点编号格式错误")
				continue
			}
			if err := doLeaveNode(nodeAddr(*tcpBase, nodeID)); err != nil {
				fmt.Printf("离开失败：%s\n", err)
			} else {
				fmt.Println("已请求该节点离开")
			}
		case "0":
			return
		default:
			fmt.Println("无效选择")
		}
	}
}

func nodeAddr(tcpBase, id int) string {
	return fmt.Sprintf("127.0.0.1:%d", tcpBase+id)
}

func doLeaveNode(addr string) error {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := protocol.WriteJSONLine(conn, protocol.Request{Type: "leave"}); err != nil {
		return err
	}
	r := bufio.NewReader(conn)
	var resp protocol.Response
	if err := protocol.ReadJSONLine(r, &resp); err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("%s", resp.Error)
	}
	return nil
}

func doInsert(filePath string, nNodes, tcpBase, blockSize int, rnd *rand.Rand) error {
	fp, err := os.Open(filepath.Clean(filePath))
	if err != nil {
		return err
	}
	defer fp.Close()

	start := time.Now()
	buf := make([]byte, blockSize)
	k := 0
	for {
		n, err := io.ReadFull(fp, buf)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			if n == 0 {
				break
			}
			data := make([]byte, n)
			copy(data, buf[:n])
			if err := putBlockToReplicas(k, data, nNodes, tcpBase, rnd); err != nil {
				return err
			}
			k++
			break
		}
		if err != nil {
			return err
		}
		data := make([]byte, n)
		copy(data, buf[:n])
		if err := putBlockToReplicas(k, data, nNodes, tcpBase, rnd); err != nil {
			return err
		}
		k++
	}
	fmt.Printf("插入完成：%d 个数据块，总耗时 %d ms\n", k, int(time.Since(start).Milliseconds()))
	return nil
}

func putBlockToReplicas(k int, data []byte, nNodes, tcpBase int, rnd *rand.Rand) error {
	n := rnd.Intn(nNodes)
	n2 := (n + 1) % nNodes

	if err := putBlock(nodeAddr(tcpBase, n), k, data); err != nil {
		return err
	}
	if err := putBlock(nodeAddr(tcpBase, n2), k, data); err != nil {
		return err
	}
	return nil
}

func putBlock(addr string, k int, data []byte) error {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	if err := protocol.WriteJSONLine(conn, protocol.Request{Type: "put", K: k, Size: len(data)}); err != nil {
		return err
	}
	if _, err := conn.Write(data); err != nil {
		return err
	}
	r := bufio.NewReader(conn)
	var resp protocol.Response
	if err := protocol.ReadJSONLine(r, &resp); err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("%s", resp.Error)
	}
	return nil
}

func doQuery(id, nNodes, tcpBase int) error {
	start := time.Now()
	type hit struct {
		node int
		resp protocol.Response
	}
	var partial *hit
	for i := 0; i < nNodes; i++ {
		addr := nodeAddr(tcpBase, i)
		resp, err := findRecord(addr, id)
		if err != nil {
			continue
		}
		if resp.OK && resp.Found && !resp.Partial {
			printRecord(resp.Record)
			fmt.Printf("查询耗时：%d ms\n", int(time.Since(start).Milliseconds()))
			return nil
		}
		if resp.OK && resp.Found && resp.Partial {
			partial = &hit{node: i, resp: resp}
			break
		}
	}
	if partial == nil {
		fmt.Println("未找到该学号")
		fmt.Printf("查询耗时：%d ms\n", int(time.Since(start).Milliseconds()))
		return nil
	}

	startK := partial.resp.StartK
	startOff := partial.resp.StartOff
	startBlock, err := getBlock(nodeAddr(tcpBase, partial.node), startK)
	if err != nil {
		return err
	}
	acc := append([]byte{}, startBlock[startOff:]...)
	rec, needsMore, err := storage.ExtractRecordFromConcat(id, acc)
	if err != nil {
		return err
	}

	nextK := startK + 1
	for needsMore {
		b, ok := broadcastGetBlock(nNodes, tcpBase, nextK)
		if !ok {
			break
		}
		acc = append(acc, b...)
		rec, needsMore, err = storage.ExtractRecordFromConcat(id, acc)
		if err != nil {
			return err
		}
		nextK++
		if len(acc) > 4*1024*1024 {
			break
		}
	}
	if needsMore || len(rec) == 0 {
		fmt.Println("未找到该学号")
		fmt.Printf("查询耗时：%d ms\n", int(time.Since(start).Milliseconds()))
		return nil
	}
	printRecord(rec)
	fmt.Printf("查询耗时：%d ms\n", int(time.Since(start).Milliseconds()))
	return nil
}

func printRecord(rec []float64) {
	if len(rec) < 5 {
		b, _ := json.Marshal(rec)
		fmt.Printf("记录：%s\n", string(b))
		return
	}
	fmt.Printf("学号：%.0f\n", rec[0])
	fmt.Printf("语文：%.1f 数学：%.1f 英语：%.1f 综合：%.1f\n", rec[1], rec[2], rec[3], rec[4])
}

func findRecord(addr string, id int) (protocol.Response, error) {
	conn, err := net.DialTimeout("tcp", addr, 500*time.Millisecond)
	if err != nil {
		return protocol.Response{}, err
	}
	defer conn.Close()

	if err := protocol.WriteJSONLine(conn, protocol.Request{Type: "find_record", ID: id}); err != nil {
		return protocol.Response{}, err
	}
	r := bufio.NewReader(conn)
	var resp protocol.Response
	if err := protocol.ReadJSONLine(r, &resp); err != nil {
		return protocol.Response{}, err
	}
	return resp, nil
}

func getBlock(addr string, k int) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	if err := protocol.WriteJSONLine(conn, protocol.Request{Type: "get_block", K: k}); err != nil {
		return nil, err
	}
	r := bufio.NewReader(conn)
	var resp protocol.Response
	if err := protocol.ReadJSONLine(r, &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("%s", resp.Error)
	}
	b, err := protocol.ReadExactly(r, resp.Size)
	return b, err
}

func broadcastGetBlock(nNodes, tcpBase, k int) ([]byte, bool) {
	for i := 0; i < nNodes; i++ {
		b, err := getBlock(nodeAddr(tcpBase, i), k)
		if err == nil {
			return b, true
		}
	}
	return nil, false
}

func doMembers(nNodes, tcpBase int) error {
	resp, err := membersFrom(nodeAddr(tcpBase, 0))
	if err != nil {
		return err
	}
	raw, _ := json.Marshal(resp.Members)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)

	type item struct {
		id   int
		udp  string
		stat string
		hb   float64
	}
	var items []item
	for k, v := range m {
		kv, _ := strconv.Atoi(k)
		vm, _ := v.(map[string]any)
		items = append(items, item{
			id:   kv,
			udp:  fmt.Sprint(vm["udp"]),
			stat: fmt.Sprint(vm["status"]),
			hb:   toFloat(vm["heartbeat"]),
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].id < items[j].id })
	for _, it := range items {
		fmt.Printf("node=%d udp=%s status=%s hb=%.0f\n", it.id, it.udp, it.stat, it.hb)
	}
	_ = nNodes
	return nil
}

func membersFrom(addr string) (protocol.Response, error) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return protocol.Response{}, err
	}
	defer conn.Close()
	if err := protocol.WriteJSONLine(conn, protocol.Request{Type: "members"}); err != nil {
		return protocol.Response{}, err
	}
	r := bufio.NewReader(conn)
	var resp protocol.Response
	if err := protocol.ReadJSONLine(r, &resp); err != nil {
		return protocol.Response{}, err
	}
	if !resp.OK {
		return protocol.Response{}, fmt.Errorf("%s", resp.Error)
	}
	return resp, nil
}

func toFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case json.Number:
		f, _ := t.Float64()
		return f
	default:
		return 0
	}
}
