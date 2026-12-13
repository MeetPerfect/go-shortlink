package shorturl

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound   = errors.New("link not found")
	ErrCodeExists = errors.New("code already exists")
	ErrExpired    = errors.New("link expired")
)

// Store 是存储接口。
// 关键设计：Service 只依赖这个接口，不依赖具体实现。
// 现在是内存实现，第二阶段换成 MySQL / Redis 时，Service 一行都不用改。
// 这就是 Go 里最常用的“面向接口编程”。
type Store interface {
	Save(link *Link) error
	Get(code string) (*Link, error)
	// IncrementClicks 原子地 +1，并返回更新后的 Link。
	// 避免“先读、再写”带来的竞态。
	IncrementClicks(code string) (*Link, error)
}

type ClickFlusher interface {
	IncrementClicksBy(code string, amount int64) error
}

// MemoryStore 是内存实现，用 RWMutex 保证并发安全。
// 适合练手和本地开发；重启后数据会丢，这是预期的。
type MemoryStore struct {
	mu    sync.RWMutex
	links map[string]*Link
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{links: make(map[string]*Link)}
}

func (s *MemoryStore) Save(link *Link) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.links[link.Code]; ok {
		return ErrCodeExists
	}
	// 存一份副本，避免调用方改了原对象影响存储里的数据
	cp := *link
	s.links[link.Code] = &cp
	return nil
}

func (s *MemoryStore) Get(code string) (*Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.links[code]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *l
	return &cp, nil
}

func (s *MemoryStore) IncrementClicks(code string) (*Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.links[code]
	if !ok {
		return nil, ErrNotFound
	}
	if l.Expired(time.Now()) {
		return nil, ErrExpired
	}
	l.Clicks++
	cp := *l
	return &cp, nil
}
