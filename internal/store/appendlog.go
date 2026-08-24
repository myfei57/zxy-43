package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// AppendLog appends one JSON object per line to path.
func AppendLog(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(v)
}

// ReadLogLines feeds each non-empty line to decode.
func ReadLogLines(path string, decode func([]byte) error) error {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		copy := append([]byte(nil), line...)
		if err := decode(copy); err != nil {
			return err
		}
	}
	return sc.Err()
}
