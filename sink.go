package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

const (
	filePrefix = "hook-"
	fileSuffix = ".log"
)

type sink struct {
	dir      string
	maxBytes int64
	mu       sync.Mutex
	file     *os.File
	path     string
	size     int64
	next     int
}

func newSink(dir string, maxBytes int64) (*sink, error) {
	if maxBytes <= 0 {
		return nil, errors.New("max bytes must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create dir: %w", err)
	}
	s := &sink{dir: dir, maxBytes: maxBytes}
	if err := s.openLatest(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *sink) openLatest() error {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return fmt.Errorf("read dir: %w", err)
	}
	latest := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		index, ok := parseIndex(entry.Name())
		if ok && index > latest {
			latest = index
		}
	}
	if latest == 0 {
		latest = 1
	}
	path := s.filePath(latest)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open active file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return fmt.Errorf("stat active file: %w", err)
	}
	s.file = file
	s.path = path
	s.size = info.Size()
	s.next = latest + 1
	return nil
}

func (s *sink) Append(payload []byte) (string, error) {
	if len(payload) == 0 {
		return "", errors.New("empty payload")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		if err := s.rotateLocked(); err != nil {
			return "", err
		}
	}
	recordLen := int64(len(payload)) + 1
	if s.size > 0 && s.size+recordLen > s.maxBytes {
		if err := s.rotateLocked(); err != nil {
			return "", err
		}
	}
	if _, err := s.file.Write(payload); err != nil {
		return "", fmt.Errorf("write payload: %w", err)
	}
	if _, err := s.file.Write([]byte{'\n'}); err != nil {
		return "", fmt.Errorf("write separator: %w", err)
	}
	s.size += recordLen
	return s.path, nil
}

func (s *sink) rotateLocked() error {
	if s.file != nil {
		if err := s.file.Close(); err != nil {
			return fmt.Errorf("close active file: %w", err)
		}
		s.file = nil
	}
	path := s.filePath(s.next)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open next file: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return fmt.Errorf("stat next file: %w", err)
	}
	s.file = file
	s.path = path
	s.size = info.Size()
	s.next++
	return nil
}

func (s *sink) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

func (s *sink) filePath(index int) string {
	return filepath.Join(s.dir, fmt.Sprintf("%s%06d%s", filePrefix, index, fileSuffix))
}

func parseIndex(name string) (int, bool) {
	if !strings.HasPrefix(name, filePrefix) || !strings.HasSuffix(name, fileSuffix) {
		return 0, false
	}
	digits := strings.TrimSuffix(strings.TrimPrefix(name, filePrefix), fileSuffix)
	if digits == "" {
		return 0, false
	}
	index, err := strconv.Atoi(digits)
	if err != nil || index <= 0 {
		return 0, false
	}
	return index, true
}
