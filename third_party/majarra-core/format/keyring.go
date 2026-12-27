package format

import (
	"bytes"
	"crypto/subtle"
	"errors"
	"fmt"
	"sync"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

// maxCachedKeys bounds a Keyring's memory. A person's files use a handful
// of salts; crafted files must not fill the cache.
const maxCachedKeys = 32

// ErrClosed is returned by a Keyring after Close.
var ErrClosed = errors.New("format: the keyring is closed")

// Keyring opens and writes many files with one password, and runs Argon2id
// only once for each salt it meets. An app that keeps a file open, with its
// earlier versions and unsaved text, would otherwise wait for Argon2id on
// every one of them.
//
// Files it writes are ordinary version 1 password files. They share the salt
// of the last file it opened or wrote, so they cost an attacker as much as
// one file does. Every write still has a new file key and new nonces.
//
// It holds the password and the derived keys in memory until Close. It is
// safe for concurrent use.
type Keyring struct {
	mu       sync.Mutex
	password []byte
	keys     map[string][]byte // prefix of a file -> KEK
	order    []string          // oldest first
	current  string            // prefix for new files, "" before the first
	closed   bool
}

// NewKeyring makes a Keyring with its own copy of password.
func NewKeyring(password []byte) *Keyring {
	return &Keyring{password: bytes.Clone(password), keys: map[string][]byte{}}
}

// Close overwrites the password and every derived key with zeros. Calls
// after it fail with ErrClosed. Closing a nil or closed Keyring does nothing.
func (k *Keyring) Close() {
	if k == nil {
		return
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	mc.Zero(k.password)
	for _, key := range k.keys {
		mc.Zero(key)
	}
	k.password, k.keys, k.order, k.current, k.closed = nil, nil, nil, "", true
}

// Clone returns a Keyring with the same password and derived keys, to be
// closed on its own.
func (k *Keyring) Clone() (*Keyring, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return nil, ErrClosed
	}
	c := &Keyring{password: bytes.Clone(k.password), keys: map[string][]byte{}, order: append([]string(nil), k.order...), current: k.current}
	for p, key := range k.keys {
		c.keys[p] = bytes.Clone(key)
	}
	return c, nil
}

// Same reports whether password is this Keyring's password.
func (k *Keyring) Same(password []byte) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return !k.closed && subtle.ConstantTimeCompare(k.password, password) == 1
}

// remember stores a derived key. The caller holds k.mu.
func (k *Keyring) remember(prefix string, key []byte) {
	if _, ok := k.keys[prefix]; ok {
		return
	}
	if len(k.order) >= maxCachedKeys {
		old := k.order[0]
		if old == k.current { // new files need this one
			old = k.order[1]
			k.order = append(k.order[:1], k.order[2:]...)
		} else {
			k.order = k.order[1:]
		}
		mc.Zero(k.keys[old])
		delete(k.keys, old)
	}
	k.keys[prefix] = key
	k.order = append(k.order, prefix)
}

// Decrypt opens a password file. See the function Decrypt for its errors.
func (k *Keyring) Decrypt(data []byte, opt *Options) ([]byte, *Header, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return nil, nil, ErrClosed
	}
	if err := checkSize(data, opt); err != nil {
		return nil, nil, err
	}
	h, err := ParseHeader(data)
	if err != nil {
		return nil, nil, err
	}
	if h.Source != SourcePassword || len(k.password) == 0 {
		return nil, h, ErrNoKey
	}
	prefix := string(h.prefix)
	kek, known := k.keys[prefix]
	if !known {
		if kek, err = mc.DeriveKey(k.password, h.Salt, h.Argon2); err != nil {
			return nil, h, fmt.Errorf("%w: %v", ErrParamsOutOfBounds, err)
		}
	}
	fk, err := mc.Unwrap(kek, h.WrapNonce, h.WrappedKey, wrapAAD(h.prefix))
	if err != nil {
		if !known {
			mc.Zero(kek) // a key that opened nothing isn't worth keeping
		}
		return nil, h, ErrWrongKey
	}
	defer mc.Zero(fk)
	k.remember(prefix, kek)
	if strongEnough(h.Argon2) {
		k.current = prefix
	}
	pt, err := openContent(data, h, fk, opt)
	return pt, h, err
}

// strongEnough reports settings that new files may keep using. A file from
// another tool may have weaker ones; saving it again upgrades it.
func strongEnough(p mc.Argon2Params) bool {
	d := mc.DefaultArgon2
	return p.MemoryKiB >= d.MemoryKiB && p.Iterations >= d.Iterations
}

// Encrypt returns plaintext as a file locked with the Keyring's password.
func (k *Keyring) Encrypt(plaintext []byte, opt *Options) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return nil, ErrClosed
	}
	if k.current == "" {
		prefix, kek, err := buildPrefix(Lock{Password: k.password})
		if err != nil {
			return nil, err
		}
		k.remember(string(prefix), kek)
		k.current = string(prefix)
	}
	return seal(plaintext, []byte(k.current), k.keys[k.current], opt)
}
