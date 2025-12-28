package storage

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
)

type BlockMeta struct {
	K    int
	Ptr  int64
	Size int
}

type Store struct {
	nodeID int
	dir    string

	mu    sync.Mutex
	idx   map[int]BlockMeta
	datFp *os.File
	idxFp *os.File
}

func NewStore(dir string, nodeID int) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	datPath := filepath.Join(dir, fmt.Sprintf("2252964-hw3-%d.dat", nodeID))
	idxPath := filepath.Join(dir, fmt.Sprintf("2252964-hw3-%d.idx", nodeID))

	datFp, err := os.OpenFile(datPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	idxFp, err := os.OpenFile(idxPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		_ = datFp.Close()
		return nil, err
	}

	s := &Store{
		nodeID: nodeID,
		dir:    dir,
		idx:    map[int]BlockMeta{},
		datFp:  datFp,
		idxFp:  idxFp,
	}
	if err := s.loadIndex(); err != nil {
		_ = datFp.Close()
		_ = idxFp.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err1 := s.datFp.Close()
	err2 := s.idxFp.Close()
	if err1 != nil {
		return err1
	}
	return err2
}

func (s *Store) loadIndex() error {
	if _, err := s.idxFp.Seek(0, 0); err != nil {
		return err
	}
	sc := bufio.NewScanner(s.idxFp)
	for sc.Scan() {
		var k int
		var ptr int64
		var size int
		if _, err := fmt.Sscanf(sc.Text(), "%d %d %d", &k, &ptr, &size); err != nil {
			continue
		}
		s.idx[k] = BlockMeta{K: k, Ptr: ptr, Size: size}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	_, err := s.idxFp.Seek(0, 2)
	return err
}

func (s *Store) PutBlock(k int, data []byte) (BlockMeta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	st, err := s.datFp.Stat()
	if err != nil {
		return BlockMeta{}, err
	}
	ptr := st.Size()
	if _, err := s.datFp.Seek(0, 2); err != nil {
		return BlockMeta{}, err
	}
	if _, err := s.datFp.Write(data); err != nil {
		return BlockMeta{}, err
	}
	meta := BlockMeta{K: k, Ptr: ptr, Size: len(data)}
	s.idx[k] = meta

	if _, err := s.idxFp.WriteString(fmt.Sprintf("%d %d %d\n", meta.K, meta.Ptr, meta.Size)); err != nil {
		return BlockMeta{}, err
	}
	return meta, nil
}

func (s *Store) HasBlock(k int) (BlockMeta, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	meta, ok := s.idx[k]
	return meta, ok
}

func (s *Store) ReadBlock(k int) ([]byte, error) {
	s.mu.Lock()
	meta, ok := s.idx[k]
	fp := s.datFp
	s.mu.Unlock()
	if !ok {
		return nil, os.ErrNotExist
	}
	buf := make([]byte, meta.Size)
	if _, err := fp.ReadAt(buf, meta.Ptr); err != nil {
		return nil, err
	}
	return buf, nil
}

type FindResult struct {
	Found    bool
	Partial  bool
	StartK   int
	StartOff int
	Record   []float64
}

func (s *Store) FindRecordByID(id int) (FindResult, error) {
	s.mu.Lock()
	keys := make([]int, 0, len(s.idx))
	metas := make(map[int]BlockMeta, len(s.idx))
	for k, v := range s.idx {
		keys = append(keys, k)
		metas[k] = v
	}
	fp := s.datFp
	s.mu.Unlock()

	sort.Ints(keys)
	if len(keys) == 0 {
		return FindResult{Found: false}, nil
	}

	pattern := []byte("[" + strconv.Itoa(id) + ",")
	const tailMax = 256
	var tail []byte
	var prevK int
	var prevSize int
	havePrev := false

	for _, k := range keys {
		meta := metas[k]
		block := make([]byte, meta.Size)
		if _, err := fp.ReadAt(block, meta.Ptr); err != nil {
			return FindResult{}, err
		}

		combined := make([]byte, 0, len(tail)+len(block))
		combined = append(combined, tail...)
		combined = append(combined, block...)

		idx := bytes.Index(combined, pattern)
		if idx >= 0 {
			startK := k
			startOff := idx - len(tail)
			if idx < len(tail) && havePrev {
				startK = prevK
				startOff = prevSize - (len(tail) - idx)
			}

			closeIdx := bytes.IndexByte(combined[idx:], ']')
			if closeIdx < 0 {
				return FindResult{Found: true, Partial: true, StartK: startK, StartOff: startOff}, nil
			}
			recBytes := combined[idx : idx+closeIdx+1]
			var rec []float64
			if err := json.Unmarshal(recBytes, &rec); err != nil {
				return FindResult{}, err
			}
			return FindResult{Found: true, Partial: false, StartK: startK, StartOff: startOff, Record: rec}, nil
		}

		if meta.Size > tailMax {
			tail = block[meta.Size-tailMax:]
		} else {
			tail = block
		}
		prevK = k
		prevSize = meta.Size
		havePrev = true
	}
	return FindResult{Found: false}, nil
}

func ExtractRecordFromConcat(id int, data []byte) ([]float64, bool, error) {
	pattern := []byte("[" + strconv.Itoa(id) + ",")
	idx := bytes.Index(data, pattern)
	if idx < 0 {
		return nil, false, nil
	}
	closeIdx := bytes.IndexByte(data[idx:], ']')
	if closeIdx < 0 {
		return nil, true, nil
	}
	recBytes := data[idx : idx+closeIdx+1]
	var rec []float64
	if err := json.Unmarshal(recBytes, &rec); err != nil {
		return nil, false, err
	}
	return rec, false, nil
}

func ExtractRecordFromStartOffset(id int, data []byte, startOff int) ([]float64, bool, error) {
	if startOff < 0 || startOff >= len(data) {
		return nil, false, errors.New("start offset out of range")
	}
	rec, partial, err := ExtractRecordFromConcat(id, data[startOff:])
	return rec, partial, err
}

