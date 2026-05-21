package ch

import (
	"context"
	"fmt"
	"sync"

	"github.com/sangam/sangam/backend/internal/crypto"
)

// Manager holds the active ClickHouse client, protected by mutex.
type Manager struct {
	mu     sync.RWMutex
	client *Client
	key    []byte
}

// NewManager creates a cluster connection manager.
func NewManager(encKey []byte) *Manager {
	return &Manager{key: encKey}
}

// SetClient replaces the active client.
func (m *Manager) SetClient(c *Client) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.client != nil {
		_ = m.client.Close()
	}
	m.client = c
}

// Client returns the active client or nil.
func (m *Manager) Client() *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.client
}

// TestConnection validates config without persisting.
func TestConnection(ctx context.Context, cfg ClusterConfig) (string, error) {
	if cfg.Port == 8123 || cfg.Port == 8443 {
		return "", fmt.Errorf("port %d is the HTTP interface; use native protocol port 9000 (or 9440 with TLS)", cfg.Port)
	}
	c, err := NewClient(ctx, cfg)
	if err != nil {
		return "", err
	}
	defer c.Close()
	return c.Ping(ctx)
}

// DecryptPassword decrypts stored cluster password.
func (m *Manager) DecryptPassword(encrypted []byte) (string, error) {
	b, err := crypto.Decrypt(m.key, encrypted)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// EncryptPassword encrypts a plaintext password.
func (m *Manager) EncryptPassword(plaintext string) ([]byte, error) {
	return crypto.Encrypt(m.key, []byte(plaintext))
}
