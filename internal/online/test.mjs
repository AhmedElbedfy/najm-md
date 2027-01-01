// Hostile texts, and the direction of Arabic lines, against the files the website serves: node internal/online/test.mjs
import { readFileSync } from "node:fs";
import { load } from "./najm.mjs";
const dir = new URL("../../docs/online/", import.meta.url);
const render = await load(dir), { draw } = await import(new URL("diagram.js", dir));
let bad = 0, n = 0;
const fail = (what, got) => { bad++; console.error("FAIL " + what + "\n  " + String(got).slice(0, 300)); };

const texts = [
  "<script>alert(1)</script>", "<img src=x onerror=alert(1)>", "<svg/onload=alert(1)>", "<iframe src=https://example.com></iframe>",
  "[a](javascript:alert(1))", "[a](JaVaScRiPt:alert(1))", "[a](java\tscript:alert(1))", "[a](&#106;avascript:alert(1))", "[a](data:text/html;base64,PHNjcmlwdD4=)", "[a](vbscript:x)", "[a](file:///c:/x)",
  "![a](javascript:alert(1))", "![a](data:image/svg+xml;base64,PHN2Zz4=)", "![a\" onerror=\"alert(1)](https://example.com/a.png)", "[a](https://example.com \"t\\\" onmouseover=alert(1)\")",
  "<a id=out href=x onclick=alert(1)>x</a>", "<base href=https://evil.example>", "<form action=https://evil.example><button>x</button></form>", "<style>*{display:none}</style>",
  "```\"><img src=x onerror=alert(1)>\nx\n```", "| <img src=x onerror=alert(1)> |\n|---|\n| x |", "x[^1]\n\n[^1]: <script>alert(1)</script>",
  "<math><mtext><table><mglyph><style><!--</style><img title=\"--&gt;&lt;img src=1 onerror=alert(1)&gt;\">",
];
for (const t of texts) {
  n++;
  const { html } = render(t);
  for (const [tag] of html.matchAll(/<[a-z][^>]*>/gi)) {
    if (/^<(script|style|svg|iframe|form|button|base|meta|link|object|embed|math|template)\b/i.test(tag)) fail(t, html);
    if (/\son\w+\s*=/i.test(tag.replace(/"[^"]*"/g, '""')) || /\sstyle=/i.test(tag.replace(/"[^"]*"/g, '""'))) fail(t, html);
    if (/(href|src)="\s*(javascript|vbscript|file|data:(?!image\/(png|jpeg|gif|webp);base64))/i.test(tag)) fail(t, html);
  }
}
if (render("x".repeat((1 << 20) + 1)).error !== "large") fail("limit", "a text over 1 MiB was read");
if (!render("مرحبًا **بك**").html.includes("<strong>بك</strong>")) fail("Arabic", render("مرحبًا **بك**").html);

const look = { dark: false, font: "Arial", bg: "#ffffff", box: "#eeeeee", side: "#eeeeee", code: "#eeeeee", ink: "#111111", muted: "#555555", sets: {} };
const drawings = [
  'flowchart LR\n A["<img src=x onerror=alert(1)>"] --> B["<script>alert(1)</script>"]', 'flowchart LR\n A --> B\n click A "javascript:alert(1)"', 'flowchart LR\n A --> B\n click A call alert(1)',
  '%%{init: {"securityLevel":"loose","themeCSS":"*{background:url(https://evil.example/x)}"}}%%\nflowchart LR\n A --> B',
  '---\nconfig:\n  securityLevel: loose\n  htmlLabels: true\n---\nflowchart LR\n A["<iframe src=https://evil.example>"] --> B', 'sequenceDiagram\n A->>B: <img src=x onerror=alert(1)>',
];
for (const t of drawings) {
  n++;
  const { svg } = await draw(t, look);
  if (/<(script|iframe|foreignObject)\b/i.test(svg) || /<[^>]*\son\w+=/i.test(svg) || /javascript:|url\(\s*['"]?https?:/i.test(svg)) fail(t, svg);
}

// A ticked task goes by its words, not by the x in its box. Every other line is left to the browser.
const { ticked } = await import(new URL("direction.js", dir));
for (const t of ["- [x] احجز الغرفة", "- [X] احجز", "* [x] **مهم** VPN", "1. [x] أول", "12) [X] ثانٍ", "  - [x] داخلية", "> - [x] اقتباس", "- [x] 5 أجهزة"]) if (ticked(t) !== "rtl") fail("ticked: " + t, ticked(t));
for (const t of ["- [ ] خذ معك", "- [x] book it", "- [x] VPN لا يعمل", "- [x](نص)", "- [x]نص", "- [x] ", "x نص", "نص [x] نص"]) if (ticked(t)) fail("not ticked: " + t, ticked(t));
// An address inside an Arabic sample stands in a <bdi dir="ltr">, or its slashes change sides.
for (const page of ["../ar/online/index.html", "../ar/guide/index.html"]) {
  const samples = [...readFileSync(new URL(page, dir), "utf8").matchAll(/<(code|pre)\b[^>]*>(?:(?!<\/\1>).)*\]\((?:<bdi dir="ltr">)?https?:(?:(?!<\/\1>).)*/gs)].map(([t]) => t).filter((t) => /[\u0600-\u06ff]/.test(t));
  if (!samples.length) fail(page, "no Arabic sample with an address");
  for (const t of samples) if (/\]\(https?:/.test(t)) fail(page, t);
}
console.log(bad ? `${bad} failed` : `all ${n} hostile texts are harmless, and Arabic lines start on the right`);
process.exit(bad ? 1 : 0);
