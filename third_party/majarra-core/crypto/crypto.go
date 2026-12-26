// Package crypto holds the primitives used by the Majarra file format:
// AES-256-GCM sealing, key wrapping and Argon2id key derivation.
//
// Callers normally use the format package instead of this one.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"

	"golang.org/x/crypto/argon2"
)

// Sizes used throughout the format.
const (
	KeySize   = 32 // AES-256 key and Argon2id output length
	NonceSize = 12 // AES-GCM nonce length
	TagSize   = 16 // AES-GCM tag length
	SaltSize  = 16 // Argon2id salt length
)

// ErrAuth means AES-GCM authentication failed: wrong key or changed data.
var ErrAuth = errors.New("crypto: authentication failed")

// ErrParams means Argon2id parameters are outside the allowed bounds.
var ErrParams = errors.New("crypto: argon2id parameters out of bounds")

// Argon2id bounds. Readers check these before deriving, so a crafted file
// cannot ask for huge memory or time.
const (
	MinMemoryKiB   = 8 * 1024
	MaxMemoryKiB   = 256 * 1024
	MinIterations  = 1
	MaxIterations  = 16
	MinParallelism = 1
	MaxParallelism = 16
)

// Argon2Params are the Argon2id cost settings stored in a file header.
type Argon2Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
}

// DefaultArgon2 is used for new password-locked files.
var DefaultArgon2 = Argon2Params{MemoryKiB: 64 * 1024, Iterations: 3, Parallelism: 4}

// Validate reports ErrParams if p is outside the allowed bounds.
func (p Argon2Params) Validate() error {
	if p.MemoryKiB < MinMemoryKiB || p.MemoryKiB > MaxMemoryKiB ||
		p.Iterations < MinIterations || p.Iterations > MaxIterations ||
		p.Parallelism < MinParallelism || p.Parallelism > MaxParallelism {
		return fmt.Errorf("%w: memory=%dKiB iterations=%d parallelism=%d", ErrParams, p.MemoryKiB, p.Iterations, p.Parallelism)
	}
	return nil
}

// DeriveKey derives a 32-byte key from password and salt with Argon2id.
// It validates p first and never runs Argon2id with out-of-bounds settings.
func DeriveKey(password, salt []byte, p Argon2Params) ([]byte, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if len(salt) != SaltSize {
		return nil, fmt.Errorf("crypto: salt must be %d bytes", SaltSize)
	}
	if len(password) == 0 {
		return nil, errors.New("crypto: empty password")
	}
	return argon2.IDKey(password, salt, p.Iterations, p.MemoryKiB, p.Parallelism, KeySize), nil
}

// Random returns n bytes from the operating system's secure random source.
func Random(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("crypto: random: %w", err)
	}
	return b, nil
}

// NewKey returns a fresh random 32-byte key.
func NewKey() ([]byte, error) { return Random(KeySize) }

func gcm(key []byte) (cipher.AEAD, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("crypto: key must be %d bytes", KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Seal encrypts plaintext with key and a new random nonce.
// It returns the nonce and the ciphertext (with tag appended).
func Seal(key, plaintext, aad []byte) (nonce, ciphertext []byte, err error) {
	a, err := gcm(key)
	if err != nil {
		return nil, nil, err
	}
	nonce, err = Random(NonceSize)
	if err != nil {
		return nil, nil, err
	}
	return nonce, a.Seal(nil, nonce, plaintext, aad), nil
}

// SealWithNonce encrypts with a caller-chosen nonce. Use it only when the
// nonce must be known before sealing (the format puts the content nonce in
// the content AAD). The caller must never reuse a nonce with the same key;
// the format guarantees this by using a new random file key every time.
func SealWithNonce(key, nonce, plaintext, aad []byte) ([]byte, error) {
	a, err := gcm(key)
	if err != nil {
		return nil, err
	}
	if len(nonce) != NonceSize {
		return nil, fmt.Errorf("crypto: nonce must be %d bytes", NonceSize)
	}
	return a.Seal(nil, nonce, plaintext, aad), nil
}

// Open decrypts ciphertext. It returns ErrAuth if the key, nonce, ciphertext
// or aad do not match, and never returns partial plaintext.
func Open(key, nonce, ciphertext, aad []byte) ([]byte, error) {
	a, err := gcm(key)
	if err != nil {
		return nil, err
	}
	if len(nonce) != NonceSize {
		return nil, ErrAuth
	}
	pt, err := a.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrAuth
	}
	return pt, nil
}

// Wrap encrypts a 32-byte key under kek. The result is KeySize+TagSize bytes.
func Wrap(kek, key, aad []byte) (nonce, wrapped []byte, err error) {
	if len(key) != KeySize {
		return nil, nil, fmt.Errorf("crypto: wrapped key must be %d bytes", KeySize)
	}
	return Seal(kek, key, aad)
}

// Unwrap reverses Wrap. It returns ErrAuth on a wrong kek or changed data.
func Unwrap(kek, nonce, wrapped, aad []byte) ([]byte, error) {
	if len(wrapped) != KeySize+TagSize {
		return nil, ErrAuth
	}
	k, err := Open(kek, nonce, wrapped, aad)
	if err != nil {
		return nil, err
	}
	if len(k) != KeySize {
		Zero(k)
		return nil, ErrAuth
	}
	return k, nil
}

// Zero overwrites b with zeros. Best effort: Go may have copied the data.
func Zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
