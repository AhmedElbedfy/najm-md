// Command genvectors writes the sample files in testdata/vectors.
// Run it only when the format changes; commit the output. Salts, keys and
// nonces are random, so each run produces different bytes.
//
//	go run ./internal/genvectors -out testdata/vectors
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	mc "github.com/AhmedElbedfy/majarra-core/crypto"
	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/vectors"
)

var fast = &mc.Argon2Params{MemoryKiB: mc.MinMemoryKiB, Iterations: 1, Parallelism: 1}

func must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func main() {
	out := flag.String("out", "testdata/vectors", "output folder")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o750); err != nil {
		log.Fatal(err)
	}
	var list []vectors.Vector
	write := func(name string, data []byte, v vectors.Vector) {
		if err := os.WriteFile(filepath.Join(*out, name), data, 0o600); err != nil {
			log.Fatal(err)
		}
		v.File = name
		list = append(list, v)
	}
	ok := func(name, note, pw string, data, pt []byte) {
		write(name, data, vectors.Vector{Note: note, Password: pw, Expect: "ok", PlaintextSHA256: sum(pt)})
	}

	pw := "correct horse battery staple"
	short := []byte("# Lab notes\n\nGateway 192.0.2.1, backup 198.51.100.1.\n")
	shortEnc := must(format.Encrypt(short, format.Lock{Password: []byte(pw), Argon2: fast}, nil))
	ok("short.md.enc", "Short file, password, fast Argon2id settings", pw, shortEnc, short)

	var lb strings.Builder
	for i := 0; lb.Len() < 200_000; i++ {
		fmt.Fprintf(&lb, "%05d | interface port%d | 203.0.113.%d | up\n", i, i%48, i%250+1)
	}
	long := []byte(lb.String())
	ok("long.md.enc", "About 200 KB, password", pw, must(format.Encrypt(long, format.Lock{Password: []byte(pw), Argon2: fast}, nil)), long)

	// #nosec G101 -- a made-up password for a published test file.
	arPw := "كلمة-سر-تجريبية"
	ar := []byte("# ملاحظات الفريق\n\nمراجعة سياسات الجدار الناري يوم الخميس.\n")
	ok("arabic.md.enc", "Arabic text and an Arabic password (UTF-8 bytes, no normalization)", arPw, must(format.Encrypt(ar, format.Lock{Password: []byte(arPw), Argon2: fast}, nil)), ar)

	ok("empty.md.enc", "Empty plaintext", pw, must(format.Encrypt(nil, format.Lock{Password: []byte(pw), Argon2: fast}, nil)), nil)

	def := []byte("Encrypted with the default Argon2id settings (64 MiB, 3, 4).\n")
	ok("default-params.md.enc", "Default Argon2id settings", pw, must(format.Encrypt(def, format.Lock{Password: []byte(pw)}, nil)), def)

	key := bytes.Repeat([]byte{0x42}, mc.KeySize) // test key only
	keyHex, keyID, aad := hex.EncodeToString(key), "space-ops-v1", "space:ops|path:runbooks/vpn.md"
	appPT := []byte("# VPN runbook\n\nPeer 203.0.113.10.\n")
	appEnc := must(format.Encrypt(appPT, format.Lock{AppKeyID: keyID, AppKey: key}, &format.Options{ExtraAAD: []byte(aad)}))
	write("appkey.md.enc", appEnc, vectors.Vector{Note: "App key with extra AAD (Majarra space file)", KeyID: keyID, AppKeyHex: keyHex, ExtraAAD: aad, Expect: "ok", PlaintextSHA256: sum(appPT)})

	re := must(format.Rewrap(shortEnc, format.Unlock{Password: []byte(pw)}, format.Lock{AppKeyID: keyID, AppKey: key}, nil))
	write("rewrapped.md.enc", re, vectors.Vector{Note: "short.md.enc re-wrapped from password to app key (Najm file imported into Majarra)", KeyID: keyID, AppKeyHex: keyHex, Expect: "ok", PlaintextSHA256: sum(short)})

	// Damaged and wrong-key cases.
	bad := func(name, note string, data []byte, v vectors.Vector, expect string) {
		v.Note, v.Expect = note, expect
		write(name, data, v)
	}
	pwV := vectors.Vector{Password: pw}
	flip := func(b []byte, i int) []byte { c := bytes.Clone(b); c[i] ^= 0x01; return c }
	h := must(format.ParseHeader(shortEnc))

	list = append(list, vectors.Vector{File: "short.md.enc", Note: "Wrong password", Password: "wrong password", Expect: "ErrWrongKey"})
	bad("tampered-salt.md.enc", "One salt byte changed", flip(shortEnc, 10+9), pwV, "ErrWrongKey")
	bad("tampered-wrapped-key.md.enc", "One byte of the wrapped file key changed", flip(shortEnc, h.Size()-12-1), pwV, "ErrWrongKey")
	bad("tampered-content-nonce.md.enc", "One content nonce byte changed", flip(shortEnc, h.Size()-1), pwV, "ErrTampered")
	bad("tampered-body.md.enc", "One ciphertext byte changed", flip(shortEnc, len(shortEnc)-20), pwV, "ErrTampered")
	bad("truncated-body.md.enc", "Last 5 bytes cut off", shortEnc[:len(shortEnc)-5], pwV, "ErrTampered")
	bad("truncated-header.md.enc", "Cut off inside the header", shortEnc[:30], pwV, "ErrTruncated")
	bad("bad-magic.md.enc", "Magic bytes changed", flip(shortEnc, 0), pwV, "ErrNotMajarra")
	fut := bytes.Clone(shortEnc)
	fut[7] = 2
	bad("future-version.md.enc", "Format version 2, not known to v1 readers", fut, pwV, "ErrUnsupportedVersion")
	fl := bytes.Clone(shortEnc)
	fl[9] = 0x80
	bad("unknown-flags.md.enc", "Non-zero flags byte", fl, pwV, "ErrBadHeader")
	huge := bytes.Clone(shortEnc)
	copy(huge[10:14], []byte{0x00, 0x10, 0x00, 0x00}) // 1 GiB of Argon2id memory
	bad("params-out-of-bounds.md.enc", "Asks for 1 GiB Argon2id memory; must be refused before deriving", huge, pwV, "ErrParamsOutOfBounds")
	bad("wrong-aad.md.enc", "App-key file opened with a different path in the extra AAD (moved file)", appEnc,
		vectors.Vector{KeyID: keyID, AppKeyHex: keyHex, ExtraAAD: "space:ops|path:other.md"}, "ErrTampered")
	other := must(format.Encrypt([]byte("another file"), format.Lock{Password: []byte(pw), Argon2: fast}, nil))
	ho := must(format.ParseHeader(other))
	cut := ho.Size() - 12
	bad("swapped-key-section.md.enc", "Key section copied from another file", append(bytes.Clone(other[:cut]), shortEnc[cut:]...), pwV, "ErrTampered")
	bad("plain-markdown.md.enc", "A plain Markdown file renamed to .md.enc", []byte("# Not encrypted\n"), pwV, "ErrNotMajarra")

	j := must(json.MarshalIndent(list, "", "  "))
	if err := os.WriteFile(filepath.Join(*out, "vectors.json"), append(j, '\n'), 0o600); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d vectors to %s\n", len(list), *out)
}
