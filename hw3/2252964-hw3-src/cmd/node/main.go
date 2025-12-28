package main

import (
	"bufio"
	"flag"
	"fmt"
	"hw3/2252964-hw3-src/internal/membership"
	"hw3/2252964-hw3-src/internal/protocol"
	"hw3/2252964-hw3-src/internal/storage"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	var (
		nodeID     = flag.Int("id", 0, "node id")
		nNodes     = flag.Int("n", 3, "total nodes")
		tcpAddr    = flag.String("tcp", "", "tcp listen addr")
		udpAddr    = flag.String("udp", "", "udp listen addr")
		mode       = flag.String("mode", "gossip", "leader|gossip")
		introducer = flag.String("introducer", "", "introducer udp addr")
		leader     = flag.String("leader", "", "leader udp addr")
		dataDir    = flag.String("data_dir", "", "data dir")
	)
	flag.Parse()

	if *tcpAddr == "" {
		*tcpAddr = fmt.Sprintf("127.0.0.1:%d", 7000+*nodeID)
	}
	if *udpAddr == "" {
		*udpAddr = fmt.Sprintf("127.0.0.1:%d", 8000+*nodeID)
	}
	if *introducer == "" {
		*introducer = fmt.Sprintf("127.0.0.1:%d", 8000)
	}
	if *leader == "" {
		*leader = fmt.Sprintf("127.0.0.1:%d", 8000)
	}
	if *dataDir == "" {
		*dataDir = filepath.Join("2252964-hw3-run")
	}

	store, err := storage.NewStore(*dataDir, *nodeID)
	if err != nil {
		panic(err)
	}
	defer store.Close()

	cfg := membership.Config{
		SelfID:         *nodeID,
		SelfUDP:        *udpAddr,
		Mode:           membership.Mode(*mode),
		IntroducerUDP:  *introducer,
		LeaderUDP:      *leader,
		FailureTimeout: 2 * time.Second,
		TickInterval:   300 * time.Millisecond,
		Fanout:         3,
	}
	memSvc, err := membership.New(cfg)
	if err != nil {
		panic(err)
	}
	memSvc.Start()
	defer memSvc.Stop()

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		memSvc.MarkLeft()
		time.Sleep(200 * time.Millisecond)
		memSvc.Stop()
		_ = store.Close()
		os.Exit(0)
	}()

	ln, err := net.Listen("tcp", *tcpAddr)
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()
		if err != nil {
			continue
		}
		go handleConn(conn, store, memSvc, *nodeID, *nNodes)
	}
}

func handleConn(conn net.Conn, store *storage.Store, memSvc *membership.Service, nodeID int, nNodes int) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	var req protocol.Request
	if err := protocol.ReadJSONLine(r, &req); err != nil {
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: err.Error()})
		return
	}

	switch req.Type {
	case "put":
		data, err := protocol.ReadExactly(r, req.Size)
		if err != nil {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: err.Error()})
			return
		}
		if _, err := store.PutBlock(req.K, data); err != nil {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: err.Error()})
			return
		}
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true})
	case "get_block":
		b, err := store.ReadBlock(req.K)
		if err != nil {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: "not_found"})
			return
		}
		if err := protocol.WriteJSONLine(conn, protocol.Response{OK: true, Size: len(b)}); err != nil {
			return
		}
		_, _ = conn.Write(b)
	case "find_record":
		res, err := store.FindRecordByID(req.ID)
		if err != nil {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: err.Error()})
			return
		}
		if !res.Found {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true, Found: false})
			return
		}
		if res.Partial {
			_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true, Found: true, Partial: true, StartK: res.StartK, StartOff: res.StartOff})
			return
		}
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true, Found: true, Partial: false, Record: res.Record})
	case "members":
		m := memSvc.MembersSnapshot()
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true, Members: m})
	case "leave":
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true})
		memSvc.MarkLeft()
		time.Sleep(200 * time.Millisecond)
		os.Exit(0)
	case "info":
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: true, Members: map[string]any{"id": nodeID, "n": nNodes}})
	default:
		_ = protocol.WriteJSONLine(conn, protocol.Response{OK: false, Error: "unknown_type"})
	}
}
