package secrets

import (
	"strings"
	"testing"
)

func TestFinds(t *testing.T) {
	cases := map[string]string{ // text -> rule ID
		"    set psksecret Lab-Psk-2026!":                          "fortios-secret",
		"set password \"My Secret 1\"":                             "fortios-secret",
		"set passwd ENC SH2aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789==": "fortios-secret",
		"set auth-password Snmpv3Auth99":                           "fortios-secret",
		"   ENC XRyZ0123456789abcdefABCDEF==":                      "fortios-enc",
		"enable secret 9 $9$abcdefghijklmn":                        "cisco-enable",
		"enable password Cisco123":                                 "cisco-enable",
		"username netops privilege 15 secret 5 $1$abcd$efgh":       "cisco-user",
		" password 7 0822455D0A16":                                 "cisco-type7",
		"crypto isakmp key Sup3rKey address 203.0.113.10":          "cisco-key",
		"tacacs-server host 192.0.2.5 key TacKey77":                "cisco-key",
		"snmp-server community Publ1cRO RO":                        "snmp-community",
		"-----BEGIN OPENSSH PRIVATE KEY-----\nb3BlbnNzaC1rZXktdjEAAAAA\n-----END OPENSSH PRIVATE KEY-----": "private-key",
		"-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA":                                                "private-key",
		"PuTTY-User-Key-File-3: ssh-ed25519\nPrivate-Lines: 1\nAAAA\nPrivate-MAC: abcd":                    "putty-key",
		"key AKIAIOSFODNN7EXAMPLE here":                                                                    "aws-key-id",
		"ghp_" + strings.Repeat("a", 36):                                                                   "github-token",
		"xoxb-123456789012-abcdefghij":                                                                     "slack-token",
		"AIza" + strings.Repeat("B", 35):                                                                   "google-api-key",
		"DefaultEndpointsProtocol=https;AccountName=x;AccountKey=" + strings.Repeat("A", 44):               "azure-storage",
		"eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxMjM0NSJ9.abcdefghijklmnop":                                       "jwt",
		"postgres://app:S3cretPw@192.0.2.20:5432/db":                                                       "url-password",
		"Authorization: Bearer abcdefghijklmnopqrstuvwxyz012345":                                           "bearer",
		"Admin password: Winter2026!":                                                                      "generic-password",
		"api_key = 'abc123def456'":                                                                         "generic-password",
	}
	for text, rule := range cases {
		f := Scan(text)
		if len(f) == 0 || f[0].RuleID != rule {
			t.Errorf("%q: got %+v, want %s", text, f, rule)
		}
	}
}

func TestIgnores(t *testing.T) {
	clean := []string{
		"set psksecret <REDACTED:psk>",
		"set password <your-password>",
		"set password ********",
		"set password-policy enable",
		"set passwd-expiry 90",
		"show running-config | include password",
		"Password: see the vault",
		"Password: stored in the password manager",
		"password: {{ vault_admin_password }}",
		"password: ${ADMIN_PASSWORD}",
		"The token is kept in the key vault.",
		"SNMP community strings must be read-only.",
		"Use `enable secret` instead of `enable password`.",
		"# Change the password every 90 days",
		"https://docs.example.com/vpn",
		"ssh admin@192.0.2.1",
		"psk: n/a",
		"ملاحظة: كلمة المرور موجودة في الخزنة",
	}
	for _, text := range clean {
		if f := Scan(text); len(f) != 0 {
			t.Errorf("false positive in %q: %+v", text, f)
		}
	}
}

func TestMaskNeverShowsSecret(t *testing.T) {
	text := "line one\n  set psksecret VeryLongSecretValue99\nline three"
	f := Scan(text)
	if len(f) != 1 || f[0].Line != 2 {
		t.Fatalf("%+v", f)
	}
	if strings.Contains(f[0].Masked, "VeryLongSecret") || !strings.Contains(f[0].Masked, "set psksecret ••••99") {
		t.Fatalf("masked: %q", f[0].Masked)
	}
	if text[f[0].Start:f[0].End] != "VeryLongSecretValue99" {
		t.Fatalf("offsets point at %q", text[f[0].Start:f[0].End])
	}
	pem := Scan("-----BEGIN PRIVATE KEY-----\nMIIBVQIBADANBgkq\n-----END PRIVATE KEY-----")
	if len(pem) != 1 || strings.Contains(pem[0].Masked, "MIIB") {
		t.Fatalf("pem masked: %+v", pem)
	}
}

func TestRedact(t *testing.T) {
	text := "config vpn ipsec phase1-interface\n    edit \"HQ\"\n        set psksecret Lab-Psk-2026!\n        set remote-gw 203.0.113.10\n    next\nend\n" +
		"Wiki password: Winter2026!\n-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA\n-----END RSA PRIVATE KEY-----\n"
	out := Redact(text, false)
	if strings.Contains(out, "Lab-Psk-2026!") || strings.Contains(out, "MIIEpA") {
		t.Fatalf("likely secret left:\n%s", out)
	}
	if !strings.Contains(out, "set psksecret <REDACTED:secret>") || !strings.Contains(out, "<REDACTED:private-key>") || !strings.Contains(out, "set remote-gw 203.0.113.10") {
		t.Fatalf("redaction wrong:\n%s", out)
	}
	if !strings.Contains(out, "Winter2026!") {
		t.Fatal("possible secret removed when all=false")
	}
	all := Redact(text, true)
	if strings.Contains(all, "Winter2026!") {
		t.Fatal("possible secret kept when all=true")
	}
	if Redact(all, true) != all || len(Scan(all)) != 0 {
		t.Fatalf("redact not idempotent: %+v", Scan(all))
	}
}

func FuzzScanRedact(f *testing.F) {
	f.Add("set psksecret abc123xyz")
	f.Add("password: hunter22 and AKIAIOSFODNN7EXAMPLE")
	f.Fuzz(func(t *testing.T, s string) {
		fs := Scan(s)
		for _, x := range fs {
			if x.Start < 0 || x.End > len(s) || x.Start >= x.End {
				t.Fatalf("bad offsets %+v", x)
			}
		}
		r := Redact(s, true)
		if again := Redact(r, true); again != r {
			t.Fatalf("not idempotent:\n%q\n%q", r, again)
		}
	})
}
