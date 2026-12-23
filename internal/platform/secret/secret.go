// Package secret encrypts credentials at rest and makes and hashes random tokens.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Box seals values with AES-256-GCM under the instance master key.
type Box struct{ aead cipher.AEAD }

// LoadOrCreate reads dir/master.key, generating it on first start.
func LoadOrCreate(dir string) (*Box, error) {
	path := filepath.Join(dir, "master.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("creating data directory: %w", err)
		}
		key = make([]byte, 32)
		rand.Read(key)
		// O_EXCL: never overwrite a key another instance just wrote.
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return nil, fmt.Errorf("writing master key: %w", err)
		}
		if _, err := f.Write(key); err != nil {
			f.Close()
			return nil, fmt.Errorf("writing master key: %w", err)
		}
		if err := f.Close(); err != nil {
			return nil, fmt.Errorf("writing master key: %w", err)
		}
	} else if err != nil {
		return nil, fmt.Errorf("reading master key: %w", err)
	}
	return New(key)
}

// New builds a Box from a 32-byte key.
func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("master key is %d bytes, want 32", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{aead}, nil
}

// Seal encrypts plain. The nonce is stored in front of the ciphertext.
func (b *Box) Seal(plain []byte) []byte {
	nonce := make([]byte, b.aead.NonceSize())
	rand.Read(nonce)
	return b.aead.Seal(nonce, nonce, plain, nil)
}

// Open decrypts a value made by Seal.
func (b *Box) Open(sealed []byte) ([]byte, error) {
	n := b.aead.NonceSize()
	if len(sealed) < n {
		return nil, errors.New("sealed value is too short")
	}
	plain, err := b.aead.Open(nil, sealed[:n], sealed[n:], nil)
	if err != nil {
		return nil, errors.New("cannot decrypt a stored credential: the master key in the data directory has changed")
	}
	return plain, nil
}

// Token returns a random token and the hash to store in its place.
func Token(prefix string) (token string, hash []byte) {
	token = prefix + rand.Text()
	return token, Hash(token)
}

// Hash returns the lookup hash of a token. Tokens hold 128 random bits, so a
// fast hash is enough; passwords use argon2 in the identity package.
func Hash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
