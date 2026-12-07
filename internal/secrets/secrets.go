// Package secrets encrypts secrets (DNS API tokens, passwords) before they are stored.
// On Windows, DPAPI with machine scope is used; elsewhere AES-256-GCM with a local key file.
package secrets

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Protector encrypts and decrypts data.
type Protector interface {
	Protect([]byte) ([]byte, error)
	Unprotect([]byte) ([]byte, error)
	Name() string
}

// Backend stores ciphertexts.
type Backend interface {
	PutSecret(ctx context.Context, name string, ciphertext []byte) error
	GetSecret(ctx context.Context, name string) ([]byte, error)
	DeleteSecret(ctx context.Context, name string) error
}

// Vault combines a protector and a storage backend.
type Vault struct {
	P Protector
	B Backend
}

// Put encrypts and stores a secret.
func (v *Vault) Put(ctx context.Context, name string, plain []byte) error {
	c, err := v.P.Protect(plain)
	if err != nil {
		return fmt.Errorf("chiffrement du secret: %w", err)
	}
	return v.B.PutSecret(ctx, name, c)
}

// Get decrypts a secret.
func (v *Vault) Get(ctx context.Context, name string) ([]byte, error) {
	c, err := v.B.GetSecret(ctx, name)
	if err != nil {
		return nil, err
	}
	return v.P.Unprotect(c)
}

// Delete removes a secret.
func (v *Vault) Delete(ctx context.Context, name string) error { return v.B.DeleteSecret(ctx, name) }

// AESProtector uses AES-256-GCM with a key stored in keyFile (mode 0600).
type AESProtector struct{ key []byte }

// NewAES loads or creates the key file.
func NewAES(keyFile string) (*AESProtector, error) {
	key, err := os.ReadFile(keyFile)
	if errors.Is(err, os.ErrNotExist) {
		key = make([]byte, 32)
		if _, err := io.ReadFull(rand.Reader, key); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(filepath.Dir(keyFile), 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(keyFile, key, 0o600); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if len(key) != 32 {
		return nil, errors.New("clé de chiffrement invalide")
	}
	return &AESProtector{key: key}, nil
}

// Name implements Protector.
func (a *AESProtector) Name() string { return "AES-256-GCM" }

// Protect implements Protector.
func (a *AESProtector) Protect(p []byte) ([]byte, error) {
	b, _ := aes.NewCipher(a.key)
	g, _ := cipher.NewGCM(b)
	nonce := make([]byte, g.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, p, nil), nil
}

// Unprotect implements Protector.
func (a *AESProtector) Unprotect(c []byte) ([]byte, error) {
	b, _ := aes.NewCipher(a.key)
	g, _ := cipher.NewGCM(b)
	if len(c) < g.NonceSize() {
		return nil, errors.New("secret corrompu")
	}
	return g.Open(nil, c[:g.NonceSize()], c[g.NonceSize():], nil)
}
