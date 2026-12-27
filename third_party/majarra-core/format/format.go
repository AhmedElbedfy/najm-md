// Package format reads and writes Majarra encrypted files (.md.enc),
// version 1, as described in SPEC.md at the root of this module.
package format

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
)

// Format constants (see SPEC.md section 3).
const (
	Magic           = "MAJARRA"
	Version    byte = 1
	maxVersion      = 1

	SourcePassword byte = 1
	SourceAppKey   byte = 2

	MaxKeyIDLen = 64

	fixedLen   = len(Magic) + 3                                        // magic, version, source, flags
	tailLen    = mc.NonceSize + mc.KeySize + mc.TagSize + mc.NonceSize // wrap nonce, wrapped key, content nonce
	pwParamLen = 4 + 4 + 1 + mc.SaltSize

	// DefaultMaxSize is the largest file Decrypt accepts unless Options.MaxSize is set.
	DefaultMaxSize = 256 << 20
)

// Errors returned by this package. Use errors.Is to test for them.
var (
	ErrNotMajarra         = errors.New("format: not a Majarra encrypted file")
	ErrUnsupportedVersion = errors.New("format: unsupported format version")
	ErrBadHeader          = errors.New("format: invalid header")
	ErrParamsOutOfBounds  = errors.New("format: key derivation settings out of bounds")
	ErrTruncated          = errors.New("format: file is truncated")
	ErrTooLarge           = errors.New("format: file is too large")
	ErrWrongKey           = errors.New("format: wrong password or key, or the key section is damaged")
	ErrTampered           = errors.New("format: content was changed or the extra AAD does not match")
	ErrNoKey              = errors.New("format: no password or app key given for this file")
)

// Header is the parsed, validated header of a file. It holds no secrets.
type Header struct {
	Version      byte
	Source       byte
	Argon2       mc.Argon2Params // set when Source == SourcePassword
	Salt         []byte          // set when Source == SourcePassword
	KeyID        string          // set when Source == SourceAppKey
	WrapNonce    []byte
	WrappedKey   []byte
	ContentNonce []byte

	prefix []byte // bytes 0..10+n, used as wrap AAD
	size   int    // total header length in bytes
}

// Size is the header length in bytes; the ciphertext starts here.
func (h *Header) Size() int { return h.size }

// Lock says how a new file, or a re-wrapped one, is protected.
// Set exactly one of Password or AppKey (with AppKeyID).
type Lock struct {
	Password []byte
	Argon2   *mc.Argon2Params // nil means mc.DefaultArgon2
	AppKeyID string
	AppKey   []byte
}

// Unlock gives what is needed to open a file. Set Password for password
// files, AppKeys for app-key files, or both if either kind may be opened.
type Unlock struct {
	Password []byte
	AppKeys  func(keyID string) ([]byte, error)
}

// Options are optional settings for Encrypt and Decrypt.
type Options struct {
	ExtraAAD []byte // chosen by the app, never stored in the file
	MaxSize  int    // Decrypt limit; 0 means DefaultMaxSize
}

func validKeyID(id string) bool {
	if len(id) < 1 || len(id) > MaxKeyIDLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

// ParseHeader reads and validates the header at the start of data.
// It does no cryptography and is safe on untrusted input.
func ParseHeader(data []byte) (*Header, error) {
	if len(data) < len(Magic) || string(data[:len(Magic)]) != Magic {
		if len(data) < len(Magic) && bytes.HasPrefix([]byte(Magic), data) {
			return nil, ErrTruncated
		}
		return nil, ErrNotMajarra
	}
	if len(data) < fixedLen {
		return nil, ErrTruncated
	}
	h := &Header{Version: data[7], Source: data[8]}
	if h.Version == 0 || h.Version > maxVersion {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedVersion, h.Version)
	}
	if data[9] != 0 {
		return nil, fmt.Errorf("%w: unknown flags", ErrBadHeader)
	}
	p := fixedLen
	switch h.Source {
	case SourcePassword:
		if len(data) < p+pwParamLen {
			return nil, ErrTruncated
		}
		h.Argon2 = mc.Argon2Params{
			MemoryKiB:   binary.BigEndian.Uint32(data[p:]),
			Iterations:  binary.BigEndian.Uint32(data[p+4:]),
			Parallelism: data[p+8],
		}
		if err := h.Argon2.Validate(); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrParamsOutOfBounds, err)
		}
		h.Salt = bytes.Clone(data[p+9 : p+pwParamLen])
		p += pwParamLen
	case SourceAppKey:
		if len(data) < p+1 {
			return nil, ErrTruncated
		}
		l := int(data[p])
		if l < 1 || l > MaxKeyIDLen {
			return nil, fmt.Errorf("%w: key ID length", ErrBadHeader)
		}
		if len(data) < p+1+l {
			return nil, ErrTruncated
		}
		h.KeyID = string(data[p+1 : p+1+l])
		if !validKeyID(h.KeyID) {
			return nil, fmt.Errorf("%w: key ID characters", ErrBadHeader)
		}
		p += 1 + l
	default:
		return nil, fmt.Errorf("%w: unknown key source %d", ErrBadHeader, h.Source)
	}
	if len(data) < p+tailLen+mc.TagSize {
		return nil, ErrTruncated
	}
	h.prefix = bytes.Clone(data[:p])
	h.WrapNonce = bytes.Clone(data[p : p+mc.NonceSize])
	p += mc.NonceSize
	h.WrappedKey = bytes.Clone(data[p : p+mc.KeySize+mc.TagSize])
	p += mc.KeySize + mc.TagSize
	h.ContentNonce = bytes.Clone(data[p : p+mc.NonceSize])
	p += mc.NonceSize
	h.size = p
	return h, nil
}

func wrapAAD(prefix []byte) []byte {
	return append([]byte("majarra-wrap-v1"), prefix...)
}

func contentAAD(version byte, nonce, extra []byte) []byte {
	b := make([]byte, 0, 32+len(nonce)+len(extra))
	b = append(b, "majarra-content-v1"...)
	b = append(b, Magic...)
	b = append(b, version)
	b = append(b, nonce...)
	// #nosec G115 -- extra is an app's space ID and path, a few hundred bytes.
	b = binary.BigEndian.AppendUint32(b, uint32(len(extra)))
	return append(b, extra...)
}

// buildPrefix makes the prefix for a new lock and returns the KEK.
// The caller must zero the KEK.
func buildPrefix(l Lock) (prefix, kek []byte, err error) {
	hasPw, hasApp := len(l.Password) > 0, len(l.AppKey) > 0 || l.AppKeyID != ""
	if hasPw == hasApp {
		return nil, nil, errors.New("format: set exactly one of Password or AppKey in Lock")
	}
	prefix = append([]byte(Magic), Version, 0, 0)
	if hasPw {
		prefix[8] = SourcePassword
		params := mc.DefaultArgon2
		if l.Argon2 != nil {
			params = *l.Argon2
		}
		if err := params.Validate(); err != nil {
			return nil, nil, fmt.Errorf("%w: %v", ErrParamsOutOfBounds, err)
		}
		salt, err := mc.Random(mc.SaltSize)
		if err != nil {
			return nil, nil, err
		}
		prefix = binary.BigEndian.AppendUint32(prefix, params.MemoryKiB)
		prefix = binary.BigEndian.AppendUint32(prefix, params.Iterations)
		prefix = append(prefix, params.Parallelism)
		prefix = append(prefix, salt...)
		kek, err = mc.DeriveKey(l.Password, salt, params)
		return prefix, kek, err
	}
	prefix[8] = SourceAppKey
	if !validKeyID(l.AppKeyID) {
		return nil, nil, fmt.Errorf("%w: key ID must be 1-%d of A-Z a-z 0-9 . _ -", ErrBadHeader, MaxKeyIDLen)
	}
	if len(l.AppKey) != mc.KeySize {
		return nil, nil, fmt.Errorf("format: app key must be %d bytes", mc.KeySize)
	}
	prefix = append(prefix, byte(len(l.AppKeyID)))
	prefix = append(prefix, l.AppKeyID...)
	return prefix, bytes.Clone(l.AppKey), nil
}

// assemble writes prefix, a newly wrapped file key, the content nonce and body.
func assemble(prefix, kek, fileKey, contentNonce, body []byte) ([]byte, error) {
	wn, wk, err := mc.Wrap(kek, fileKey, wrapAAD(prefix))
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(prefix)+tailLen+len(body))
	out = append(out, prefix...)
	out = append(out, wn...)
	out = append(out, wk...)
	out = append(out, contentNonce...)
	return append(out, body...), nil
}

// Encrypt returns plaintext as a Majarra encrypted file locked by l.
func Encrypt(plaintext []byte, l Lock, opt *Options) ([]byte, error) {
	prefix, kek, err := buildPrefix(l)
	if err != nil {
		return nil, err
	}
	defer mc.Zero(kek)
	return seal(plaintext, prefix, kek, opt)
}

// seal encrypts plaintext with a new file key, wrapped by kek.
func seal(plaintext, prefix, kek []byte, opt *Options) ([]byte, error) {
	var extra []byte
	if opt != nil {
		extra = opt.ExtraAAD
	}
	fileKey, err := mc.NewKey()
	if err != nil {
		return nil, err
	}
	defer mc.Zero(fileKey)
	// The content nonce is part of the content AAD, so pick it first.
	cn, err := mc.Random(mc.NonceSize)
	if err != nil {
		return nil, err
	}
	body, err := mc.SealWithNonce(fileKey, cn, plaintext, contentAAD(Version, cn, extra))
	if err != nil {
		return nil, err
	}
	return assemble(prefix, kek, fileKey, cn, body)
}

// checkSize applies the reader's limit.
func checkSize(data []byte, opt *Options) error {
	max := DefaultMaxSize
	if opt != nil && opt.MaxSize > 0 {
		max = opt.MaxSize
	}
	if len(data) > max {
		return ErrTooLarge
	}
	return nil
}

// unwrapFileKey checks size, parses the header and unwraps the file key.
// The caller must zero the returned key.
func unwrapFileKey(data []byte, u Unlock, opt *Options) (*Header, []byte, error) {
	if err := checkSize(data, opt); err != nil {
		return nil, nil, err
	}
	h, err := ParseHeader(data)
	if err != nil {
		return nil, nil, err
	}
	var kek []byte
	switch h.Source {
	case SourcePassword:
		if len(u.Password) == 0 {
			return h, nil, ErrNoKey
		}
		kek, err = mc.DeriveKey(u.Password, h.Salt, h.Argon2)
		if err != nil {
			return h, nil, fmt.Errorf("%w: %v", ErrParamsOutOfBounds, err)
		}
	case SourceAppKey:
		if u.AppKeys == nil {
			return h, nil, ErrNoKey
		}
		k, err := u.AppKeys(h.KeyID)
		if err != nil || len(k) != mc.KeySize {
			return h, nil, ErrWrongKey
		}
		kek = bytes.Clone(k)
	}
	defer mc.Zero(kek)
	fk, err := mc.Unwrap(kek, h.WrapNonce, h.WrappedKey, wrapAAD(h.prefix))
	if err != nil {
		return h, nil, ErrWrongKey
	}
	return h, fk, nil
}

// Decrypt opens a Majarra encrypted file. It returns the plaintext and the
// parsed header, or one of the package errors. It never returns partial
// plaintext.
func Decrypt(data []byte, u Unlock, opt *Options) ([]byte, *Header, error) {
	h, fk, err := unwrapFileKey(data, u, opt)
	if err != nil {
		return nil, h, err
	}
	defer mc.Zero(fk)
	pt, err := openContent(data, h, fk, opt)
	return pt, h, err
}

// openContent decrypts the part after the header with the file key.
func openContent(data []byte, h *Header, fileKey []byte, opt *Options) ([]byte, error) {
	var extra []byte
	if opt != nil {
		extra = opt.ExtraAAD
	}
	pt, err := mc.Open(fileKey, h.ContentNonce, data[h.size:], contentAAD(h.Version, h.ContentNonce, extra))
	if err != nil {
		return nil, ErrTampered
	}
	return pt, nil
}

// Rewrap changes how a file is unlocked (for example from a password to an
// app key, or a password change) without decrypting the content. The
// content nonce and ciphertext are kept as they are. Rewrap does not check
// the content; call Decrypt first if you need to know the content is intact.
func Rewrap(data []byte, u Unlock, newLock Lock, opt *Options) ([]byte, error) {
	h, fk, err := unwrapFileKey(data, u, opt)
	if err != nil {
		return nil, err
	}
	defer mc.Zero(fk)
	prefix, kek, err := buildPrefix(newLock)
	if err != nil {
		return nil, err
	}
	defer mc.Zero(kek)
	return assemble(prefix, kek, fk, h.ContentNonce, data[h.size:])
}
