package sanitize

import (
	"strings"
	"testing"
)

func TestStripsDangerousHTML(t *testing.T) {
	cases := []string{
		`<script>alert(1)</script>`,
		`<img src=x onerror=alert(1)>`,
		`<a href="javascript:alert(1)">x</a>`,
		`<a href="JaVaScRiPt:alert(1)">x</a>`,
		`<a href="jav&#x09;ascript:alert(1)">x</a>`,
		`<a href="vbscript:msgbox(1)">x</a>`,
		`<a href="data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==">x</a>`,
		`<a href="file:///etc/passwd">x</a>`,
		`<iframe src="https://example.com"></iframe>`,
		`<svg onload=alert(1)><circle/></svg>`,
		`<math><mi xlink:href="javascript:alert(1)">x</mi></math>`,
		`<style>body{display:none}</style>`,
		`<p style="background:url(javascript:alert(1))">x</p>`,
		`<form action="https://evil.example"><input name=q></form>`,
		`<object data="x.swf"></object><embed src="x.swf">`,
		`<base href="https://evil.example/"><meta http-equiv="refresh" content="0;url=https://evil.example"><link rel=stylesheet href=x>`,
		`<details open ontoggle=alert(1)>x</details>`,
		`<noscript><p title="</noscript><img src=x onerror=alert(1)>"></noscript>`,
		`<img src="data:image/svg+xml;base64,PHN2Zz48L3N2Zz4=">`,
		`<input type="text" autofocus onfocus=alert(1)>`,
		`<h1 id="location">x</h1><a id="__proto__">y</a>`,
		`<code class="language-x&quot; onmouseover=&quot;alert(1)">x</code>`,
		`<span class="mj-remote-image" data-remote-src="javascript:alert(1)">x</span>`,
		`<template><img src=x onerror=alert(1)></template>`,
	}
	bad := []string{"<script", "onerror", "onload", "ontoggle", "onfocus", "onmouseover", "javascript:", "vbscript:", "data:text", "file:", "<iframe", "<svg", "<math", "<style", "style=", "<form", "<object", "<embed", "<base", "<meta", "<link", "id=\"location\"", "__proto__", "svg+xml", "type=\"text\"", "<template"}
	for _, c := range cases {
		out := strings.ToLower(HTML(c))
		for _, b := range bad {
			if strings.Contains(out, strings.ToLower(b)) {
				t.Errorf("input %q\noutput %q\ncontains %q", c, out, b)
			}
		}
	}
}

func TestKeepsSafeHTML(t *testing.T) {
	keep := map[string]string{
		`<a href="https://example.com">x</a>`:                                                `href="https://example.com"`,
		`<a href="#h-steps">x</a>`:                                                           `href="#h-steps"`,
		`<a href="mailto:noc@example.com">x</a>`:                                             `mailto:`,
		`<img src="img/a.png" alt="diagram">`:                                                `src="img/a.png"`,
		`<img src="data:image/png;base64,iVBORw0KGgo=">`:                                     `data:image/png;base64,iVBORw0KGgo=`,
		`<code class="language-fortios">x</code>`:                                            `language-fortios`,
		`<h2 id="h-الخطوات" dir="auto">x</h2>`:                                               `id="h-الخطوات"`,
		`<td align="right">1</td>`:                                                           `align="right"`,
		`<input checked="" disabled="" type="checkbox">`:                                     `type="checkbox"`,
		`<span class="mj-remote-image" data-remote-src="https://example.com/a.png">x</span>`: `data-remote-src="https://example.com/a.png"`,
	}
	for in, want := range keep {
		if out := HTML(in); !strings.Contains(out, want) {
			t.Errorf("input %q\noutput %q\nlost %q", in, out, want)
		}
	}
	if out := HTML(`<a href="https://example.com">x</a>`); !strings.Contains(out, `rel="nofollow noreferrer"`) {
		t.Errorf("link without rel: %s", out)
	}
}
