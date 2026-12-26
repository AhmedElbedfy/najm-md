# majarra-core

Shared, security-critical Go code for two apps:

- **Najm** (نجم), a fast desktop Markdown viewer: repo `najm-md`
- **Majarra** (مجرة), a self-hosted team docs server: repo `majarra-docs`

Version 0.3.0. Status: early, not audited. Do not rely on it for real secrets yet.

## What's in it

| Package | Job | Since |
|---|---|---|
| `crypto` | AES-256-GCM, key wrap, Argon2id with hard bounds | 0.1.0 |
| `format` | The `.md.enc` encrypted file format (SPEC.md) | 0.1.0 |
| `vectors` | Loads the shared test vectors for app CI | 0.1.0 |
| `render` | Markdown to safe HTML, headings, front matter, Arabic direction | 0.2.0 |
| `sanitize` | Allow-list HTML sanitizer used by render | 0.2.0 |
| `fsguard` | Keeps file access inside one folder; atomic saves with conflict check | 0.3.0 |
| `secrets` | Finds, masks and redacts passwords, keys and tokens | 0.3.0 |
| `theme` | Five shared themes, light and dark, as CSS variables | 0.3.0 |

## Use

```go
import (
	"github.com/AhmedElbedfy/majarra-core/format"
	"github.com/AhmedElbedfy/majarra-core/render"
)

enc, err := format.Encrypt([]byte("# notes"), format.Lock{Password: pw}, nil)
pt, hdr, err := format.Decrypt(enc, format.Unlock{Password: pw}, nil)

res, err := render.Render(pt, nil) // res.HTML is sanitized
```

Read [SPEC.md](SPEC.md) for the file format and [AGENTS.md](AGENTS.md) for the threat model and how the code is organized.

## Test

```bash
go test -race ./...
go test ./format -run '^$' -fuzz FuzzParseHeader -fuzztime 30s   # also FuzzDecryptAppKey, FuzzTamper
go test ./render -run '^$' -fuzz FuzzRender -fuzztime 30s
go test ./fsguard -run '^$' -fuzz FuzzClean -fuzztime 30s
go test ./secrets -run '^$' -fuzz FuzzScanRedact -fuzztime 30s
scripts/notes.sh check
```

## Security

See [SECURITY.md](SECURITY.md). License: not chosen yet.
