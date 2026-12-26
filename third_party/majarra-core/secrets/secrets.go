// Package secrets finds passwords, keys and tokens pasted into Markdown,
// so Najm and Majarra can warn before a file is saved in plain text, and
// can redact them on export.
//
// It is a safety net, not a guarantee: it uses patterns, so it can miss
// secrets in unusual formats and can flag text that only looks like one.
package secrets

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Severity says how sure a rule is.
type Severity int

const (
	// Likely means the pattern is specific (a private key, a FortiOS psksecret).
	Likely Severity = 2
	// Possible means a generic pattern such as "password: ...".
	Possible Severity = 1
)

// Finding is one suspected secret. It never holds the secret itself.
type Finding struct {
	RuleID   string
	Name     string
	Severity Severity
	Line     int    // 1-based
	Masked   string // the line with the secret replaced by bullets and its last 2 characters
	Start    int    // byte offset of the secret in the whole text
	End      int
}

// Rule is one pattern. Group is the submatch that holds the secret (0 = whole match).
type Rule struct {
	ID       string
	Name     string
	Label    string // used in <REDACTED:label>
	Severity Severity
	Re       *regexp.Regexp
	Group    int
}

// Rules are checked in order; the first rule that covers a span wins.
var Rules = []Rule{
	{"fortios-secret", "FortiOS password or pre-shared key", "secret", Likely,
		regexp.MustCompile(`(?im)^[ \t]*set[ \t]+(?:psksecret|password|passwd|secret|passphrase|auth-password|priv-password|radius-secret|server-secret|ldap-password|sso-password|pre-shared-key|psk)[ \t]+("[^"\r\n]+"|ENC[ \t]+\S+|\S+)`), 1},
	{"fortios-enc", "FortiOS ENC encrypted value", "secret", Likely,
		regexp.MustCompile(`\bENC[ \t]+([A-Za-z0-9+/=]{16,})`), 1},
	{"cisco-enable", "Cisco enable secret or password", "secret", Likely,
		regexp.MustCompile(`(?im)\benable[ \t]+(?:secret|password)(?:[ \t]+level[ \t]+\d+)?(?:[ \t]+\d)?[ \t]+(\S+)`), 1},
	{"cisco-user", "Cisco username password", "secret", Likely,
		regexp.MustCompile(`(?im)\busername[ \t]+\S+(?:[ \t]+privilege[ \t]+\d+)?(?:[ \t]+algorithm-type[ \t]+\S+)?[ \t]+(?:secret|password)(?:[ \t]+\d)?[ \t]+(\S+)`), 1},
	{"cisco-type7", "Cisco type 7 password", "secret", Likely,
		regexp.MustCompile(`(?im)\bpassword[ \t]+7[ \t]+([0-9A-Fa-f]{4,})`), 1},
	{"cisco-key", "Pre-shared, TACACS or RADIUS key", "psk", Likely,
		regexp.MustCompile(`(?im)\b(?:crypto[ \t]+isakmp[ \t]+key|pre-shared-key(?:[ \t]+(?:local|remote|address[ \t]+\S+))?|key-string|(?:tacacs|radius)-server(?:[ \t]+host[ \t]+\S+)?[ \t]+key|wpa-psk[ \t]+ascii)(?:[ \t]+\d)?[ \t]+(\S+)`), 1},
	{"snmp-community", "SNMP community", "community", Likely,
		regexp.MustCompile(`(?im)\bsnmp-server[ \t]+community[ \t]+(\S+)`), 1},
	{"private-key", "Private key", "private-key", Likely,
		regexp.MustCompile(`-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY-----[\s\S]*?(?:-----END (?:[A-Z0-9]+ )*PRIVATE KEY-----|\z)`), 0},
	{"putty-key", "PuTTY private key", "private-key", Likely,
		regexp.MustCompile(`(?m)^PuTTY-User-Key-File-\d:[\s\S]*?(?:Private-MAC:[^\r\n]*|\z)`), 0},
	{"aws-key-id", "AWS access key ID", "key", Likely, regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`), 0},
	{"github-token", "GitHub token", "token", Likely, regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})\b`), 0},
	{"slack-token", "Slack token", "token", Likely, regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}\b`), 0},
	{"google-api-key", "Google API key", "key", Likely, regexp.MustCompile(`\bAIza[0-9A-Za-z_\-]{35}\b`), 0},
	{"azure-storage", "Azure storage account key", "key", Likely,
		regexp.MustCompile(`(?i)AccountKey=([A-Za-z0-9+/=]{40,})`), 1},
	{"jwt", "JSON Web Token", "token", Likely,
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}`), 0},
	{"url-password", "Password inside a URL or connection string", "secret", Likely,
		regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^:@/\s]+:([^@\s/]+)@`), 1},
	{"bearer", "Bearer token", "token", Likely,
		regexp.MustCompile(`(?i)\bauthorization:[ \t]*bearer[ \t]+([A-Za-z0-9._~+/-]{20,}=*)`), 1},
	{"generic-password", "Password or key written as text", "secret", Possible,
		regexp.MustCompile(`(?i)\b(?:password|passwd|pwd|passphrase|secret|api[_-]?key|access[_-]?token|token|psk|pre-shared key|community)\b[ \t]*[:=][ \t]*("[^"\r\n]+"|'[^'\r\n]+'|[^\s,;|]+)`), 1},
}

var placeholder = regexp.MustCompile(`(?i)^["']?(?:<[^>]*>|\{\{[^}]*\}\}|\$\{[^}]*\}|\*+|x{3,}|\.{3,}|•+|redacted|changeme|change-me|none|null|n/?a|tbd|empty|example|placeholder|your[_-]?\S*|(?:see|stored|kept|ask|in|vault|keepass|bitwarden|1password|lastpass)\b.*)["']?$`)

// isPlaceholder reports values that are clearly not real secrets.
func isPlaceholder(v string) bool {
	v = strings.TrimSpace(v)
	return v == "" || placeholder.MatchString(v) || strings.Contains(v, "<REDACTED:")
}

// MaxScanSize is the largest text Scan looks at; longer text is scanned up to this size.
const MaxScanSize = 8 << 20

type span struct {
	start, end int
	rule       *Rule
}

func find(text string) []span {
	if len(text) > MaxScanSize {
		text = text[:MaxScanSize]
	}
	var spans []span
	overlaps := func(s, e int) bool {
		for _, x := range spans {
			if s < x.end && e > x.start {
				return true
			}
		}
		return false
	}
	for i := range Rules {
		r := &Rules[i]
		for _, m := range r.Re.FindAllStringSubmatchIndex(text, -1) {
			s, e := m[2*r.Group], m[2*r.Group+1]
			if s < 0 {
				continue
			}
			v := text[s:e]
			if r.Group > 0 && isPlaceholder(v) {
				continue
			}
			if r.Group > 0 && len(strings.Trim(v, `"'`)) < 3 {
				continue
			}
			if overlaps(s, e) {
				continue
			}
			spans = append(spans, span{s, e, r})
		}
	}
	// sort by start
	for i := 1; i < len(spans); i++ {
		for j := i; j > 0 && spans[j].start < spans[j-1].start; j-- {
			spans[j], spans[j-1] = spans[j-1], spans[j]
		}
	}
	return spans
}

// Scan returns the suspected secrets in text, in order.
func Scan(text string) []Finding {
	spans := find(text)
	out := make([]Finding, 0, len(spans))
	for _, sp := range spans {
		ls := strings.LastIndexByte(text[:sp.start], '\n') + 1
		rest := ""
		if !strings.Contains(text[sp.start:sp.end], "\n") {
			rest = firstLine(text[sp.end:])
		}
		masked := strings.TrimRight(text[ls:sp.start]+mask(text[sp.start:sp.end])+rest, "\r")
		out = append(out, Finding{
			RuleID: sp.rule.ID, Name: sp.rule.Name, Severity: sp.rule.Severity,
			Line:   strings.Count(text[:sp.start], "\n") + 1,
			Masked: truncate(masked, 200),
			Start:  sp.start, End: sp.end,
		})
	}
	return out
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func mask(secret string) string {
	if strings.Contains(secret, "\n") {
		return "•••• (multi-line secret)"
	}
	r := []rune(strings.Trim(secret, `"'`))
	if len(r) <= 6 {
		return "••••"
	}
	return "••••" + string(r[len(r)-2:])
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// Redact returns text with every Likely secret (and, if all is true, every
// Possible one) replaced by <REDACTED:label>. Running it twice changes nothing.
func Redact(text string, all bool) string {
	spans := find(text)
	var b strings.Builder
	last := 0
	for _, sp := range spans {
		if sp.rule.Severity < Likely && !all {
			continue
		}
		b.WriteString(text[last:sp.start])
		b.WriteString("<REDACTED:" + sp.rule.Label + ">")
		last = sp.end
	}
	b.WriteString(text[last:])
	return b.String()
}
