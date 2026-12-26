package open

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// sampleREADME builds a README-like document of about n kilobytes: headings,
// lists, a table, code blocks and links.
func sampleREADME(n int) string {
	var b strings.Builder
	b.WriteString("# Branch firewall runbook\n\n")
	for i := 0; b.Len() < n*1024; i++ {
		fmt.Fprintf(&b, "## Step %d\n\nCheck the tunnel to **198.51.100.%d** and the [notes](other.md).\n\n", i, i%250)
		b.WriteString("- item one\n- item two\n  - nested `code`\n\n| Site | Peer | State |\n|---|---|---|\n| HQ | 203.0.113.1 | up |\n\n")
		b.WriteString("```\nconfig vpn ipsec phase1-interface\n    edit \"to-hq\"\n        set remote-gw 192.0.2.1\n    next\nend\n```\n\n")
	}
	return b.String()
}

func benchLoad(b *testing.B, kb int) {
	dir := b.TempDir()
	p := filepath.Join(dir, "README.md")
	os.WriteFile(p, []byte(sampleREADME(kb)), 0o644)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f, err := Load(p)
		if err != nil {
			b.Fatal(err)
		}
		f.Close()
	}
}

func BenchmarkLoad20KB(b *testing.B)  { benchLoad(b, 20) }
func BenchmarkLoad200KB(b *testing.B) { benchLoad(b, 200) }
func BenchmarkLoad2MB(b *testing.B)   { benchLoad(b, 2048) }
