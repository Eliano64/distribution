package protocol

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
)

type Request struct {
	Type       string `json:"type"`
	K          int    `json:"k,omitempty"`
	Size       int    `json:"size,omitempty"`
	ID         int    `json:"id,omitempty"`
	StartK     int    `json:"start_k,omitempty"`
	StartOff   int    `json:"start_off,omitempty"`
	MaxBytes   int    `json:"max_bytes,omitempty"`
	MemberMode string `json:"member_mode,omitempty"`
}

type Response struct {
	OK      bool        `json:"ok"`
	Error   string      `json:"error,omitempty"`
	Found   bool        `json:"found,omitempty"`
	Partial bool        `json:"partial,omitempty"`
	StartK  int         `json:"start_k,omitempty"`
	StartOff int        `json:"start_off,omitempty"`
	Record  []float64   `json:"record,omitempty"`
	Size    int         `json:"size,omitempty"`
	Members any         `json:"members,omitempty"`
}

func WriteJSONLine(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := w.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}

func ReadJSONLine(r *bufio.Reader, v any) error {
	line, err := r.ReadBytes('\n')
	if err != nil {
		return err
	}
	if err := json.Unmarshal(line, v); err != nil {
		return fmt.Errorf("invalid json line: %w", err)
	}
	return nil
}

func ReadExactly(r io.Reader, n int) ([]byte, error) {
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

