package store

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type Store struct {
	dir   string
	mu    sync.RWMutex
	cache map[string][]byte
}

func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir, cache: make(map[string][]byte)}, nil
}

func (s *Store) path(key string) string {
	return filepath.Join(s.dir, filepath.Base(key))
}

func (s *Store) Save(key string, value []byte) error {
	target := s.path(key)
	temp := target + ".tmp"
	if err := os.WriteFile(temp, value, 0o644); err != nil {
		return err
	}
	if err := os.Rename(temp, target); err != nil {
		return err
	}
	s.mu.Lock()
	s.cache[key] = append([]byte(nil), value...)
	s.mu.Unlock()
	return nil
}

func (s *Store) Load(key string) ([]byte, bool, error) {
	s.mu.RLock()
	if value, ok := s.cache[key]; ok {
		s.mu.RUnlock()
		return append([]byte(nil), value...), true, nil
	}
	s.mu.RUnlock()
	value, err := os.ReadFile(s.path(key))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	s.mu.Lock()
	s.cache[key] = append([]byte(nil), value...)
	s.mu.Unlock()
	return value, true, nil
}

func (s *Store) List(prefix string) []string {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil
	}
	var keys []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, prefix) && !strings.HasSuffix(name, ".tmp") {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	return keys
}
