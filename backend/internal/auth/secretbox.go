package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

// SecretBox encrypts values the server must read back later, such as the
// password Subsonic clients sign their requests with (md5(password + salt)).
// AES-256-GCM; the key lives in a file of the data directory, not the database.
type SecretBox struct {
	aead cipher.AEAD
}

// LoadOrCreateSecretBox opens the box whose key is <dataDir>/.subsonic_key,
// creating the key on first use.
func LoadOrCreateSecretBox(dataDir string) (*SecretBox, error) {
	key, err := loadOrCreateKey(dataDir, ".subsonic_key")
	if err != nil {
		return nil, err
	}
	return NewSecretBox(key)
}

// NewSecretBox opens a box with a 32-byte key.
func NewSecretBox(key []byte) (*SecretBox, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("secret box cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("secret box gcm: %w", err)
	}
	return &SecretBox{aead: aead}, nil
}

// Seal encrypts plain into base64 text.
func (b *SecretBox) Seal(plain string) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("secret box nonce: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b.aead.Seal(nonce, nonce, []byte(plain), nil)), nil
}

// Open decrypts what Seal returned.
func (b *SecretBox) Open(sealed string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(sealed)
	if err != nil {
		return "", fmt.Errorf("secret box decode: %w", err)
	}
	n := b.aead.NonceSize()
	if len(data) < n {
		return "", errors.New("secret box: value too short")
	}
	plain, err := b.aead.Open(nil, data[:n], data[n:], nil)
	if err != nil {
		return "", fmt.Errorf("secret box open: %w", err)
	}
	return string(plain), nil
}
