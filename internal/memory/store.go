package memory

import (
	"fmt"
	"sync"
	"time"

	"github.com/openclaw/openclaw-go/internal/config"
	"github.com/openclaw/openclaw-go/pkg/models"
)

// Store 存储接口
type Store interface {
	GetSession(sessionID string) (*Session, error)
	UpdateSession(session *Session) error
	DeleteSession(sessionID string) error

	Get(key string) (any, error)
	Set(key string, value any, ttl time.Duration) error
	Delete(key string) error

	Search(query string, limit int) ([]*models.Message, error)

	Close() error
}

// Session 会话
type Session struct {
	ID        string
	Messages  []*models.Message
	CreatedAt time.Time
	UpdatedAt time.Time
	Metadata  map[string]string
}

// NewStore 创建新的存储
func NewStore(cfg config.MemoryConfig) (Store, error) {
	switch cfg.Type {
	case "memory":
		return NewMemoryStore(cfg)
	case "sqlite":
		return NewSQLiteStore(cfg)
	case "postgres":
		return NewPostgresStore(cfg)
	case "redis":
		return NewRedisStore(cfg)
	default:
		return NewMemoryStore(cfg) // 默认使用内存存储
	}
}

// MemoryStore 内存存储实现
type MemoryStore struct {
	sessions  map[string]*Session
	data      map[string]*storeEntry
	maxMsgs   int
	mu        sync.RWMutex
}

type storeEntry struct {
	value     any
	expiresAt time.Time
}

// NewMemoryStore 创建内存存储
func NewMemoryStore(cfg config.MemoryConfig) (*MemoryStore, error) {
	return &MemoryStore{
		sessions: make(map[string]*Session),
		data:     make(map[string]*storeEntry),
		maxMsgs:  cfg.MaxMessages,
	}, nil
}

// GetSession 获取会话
func (s *MemoryStore) GetSession(sessionID string) (*Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	return s, nil
}

// UpdateSession 更新会话
func (s *MemoryStore) UpdateSession(session *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	session.UpdatedAt = time.Now()

	// 限制消息数量
	if s.maxMsgs > 0 && len(session.Messages) > s.maxMsgs {
		// 保留最近的消息
		start := len(session.Messages) - s.maxMsgs
		session.Messages = session.Messages[start:]
	}

	s.sessions[session.ID] = session
	return nil
}

// DeleteSession 删除会话
func (s *MemoryStore) DeleteSession(sessionID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, sessionID)
	return nil
}

// Get 获取数据
func (s *MemoryStore) Get(key string) (any, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, ok := s.data[key]
	if !ok {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	// 检查是否过期
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return entry.value, nil
}

// Set 设置数据
func (s *MemoryStore) Set(key string, value any, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	s.data[key] = &storeEntry{
		value:     value,
		expiresAt: expiresAt,
	}

	return nil
}

// Delete 删除数据
func (s *MemoryStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.data, key)
	return nil
}

// Search 搜索消息（简单实现，实际应该使用向量搜索）
func (s *MemoryStore) Search(query string, limit int) ([]*models.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// TODO: 实现向量搜索
	// 这里只是一个占位实现
	var results []*models.Message

	for _, session := range s.sessions {
		for _, msg := range session.Messages {
			if len(results) >= limit {
				break
			}
			results = append(results, msg)
		}
	}

	return results, nil
}

// Close 关闭存储
func (s *MemoryStore) Close() error {
	return nil
}

// SQLiteStore SQLite 存储实现（占位）
type SQLiteStore struct{}

func NewSQLiteStore(cfg config.MemoryConfig) (*SQLiteStore, error) {
	return &SQLiteStore{}, nil
}

func (s *SQLiteStore) GetSession(sessionID string) (*Session, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *SQLiteStore) UpdateSession(session *Session) error {
	return fmt.Errorf("not implemented")
}

func (s *SQLiteStore) DeleteSession(sessionID string) error {
	return fmt.Errorf("not implemented")
}

func (s *SQLiteStore) Get(key string) (any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *SQLiteStore) Set(key string, value any, ttl time.Duration) error {
	return fmt.Errorf("not implemented")
}

func (s *SQLiteStore) Delete(key string) error {
	return fmt.Errorf("not implemented")
}

func (s *SQLiteStore) Search(query string, limit int) ([]*models.Message, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *SQLiteStore) Close() error {
	return nil
}

// PostgresStore Postgres 存储实现（占位）
type PostgresStore struct{}

func NewPostgresStore(cfg config.MemoryConfig) (*PostgresStore, error) {
	return &PostgresStore{}, nil
}

func (s *PostgresStore) GetSession(sessionID string) (*Session, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *PostgresStore) UpdateSession(session *Session) error {
	return fmt.Errorf("not implemented")
}

func (s *PostgresStore) DeleteSession(sessionID string) error {
	return fmt.Errorf("not implemented")
}

func (s *PostgresStore) Get(key string) (any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *PostgresStore) Set(key string, value any, ttl time.Duration) error {
	return fmt.Errorf("not implemented")
}

func (s *PostgresStore) Delete(key string) error {
	return fmt.Errorf("not implemented")
}

func (s *PostgresStore) Search(query string, limit int) ([]*models.Message, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *PostgresStore) Close() error {
	return nil
}

// RedisStore Redis 存储实现（占位）
type RedisStore struct{}

func NewRedisStore(cfg config.MemoryConfig) (*RedisStore, error) {
	return &RedisStore{}, nil
}

func (s *RedisStore) GetSession(sessionID string) (*Session, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *RedisStore) UpdateSession(session *Session) error {
	return fmt.Errorf("not implemented")
}

func (s *RedisStore) DeleteSession(sessionID string) error {
	return fmt.Errorf("not implemented")
}

func (s *RedisStore) Get(key string) (any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *RedisStore) Set(key string, value any, ttl time.Duration) error {
	return fmt.Errorf("not implemented")
}

func (s *RedisStore) Delete(key string) error {
	return fmt.Errorf("not implemented")
}

func (s *RedisStore) Search(query string, limit int) ([]*models.Message, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *RedisStore) Close() error {
	return nil
}
