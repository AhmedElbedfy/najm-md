// Builds what the try-it page needs into docs/online. Run from anywhere:
//   node internal/online/build.mjs          build
//   node internal/online/build.mjs check    fail if the page is out of step with the app
// Needs Go and Node, and no npm package. NOTES.md says when to run it.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { gzipSync } from "node:zlib";
import { load } from "./najm.mjs";

const root = new URL("../../", import.meta.url), dir = new URL("docs/online/", root);
const at = (p) => fileURLToPath(new URL(p, root));
const GO = "go1.26.12"; // the Go that built Najm 1.0.0
const COPIES = [["frontend/dist/vendor/editor.js", "editor.js"], ["frontend/dist/vendor/diagram.js", "diagram.js"], ["frontend/dist/licenses.txt", "licenses.txt"]];

// The files the WebAssembly comes from. Their hash is kept beside it.
function sources() {
  const h = createHash("sha256");
  const list = ["internal/online/main.go", "go.sum", ...["render", "sanitize"].flatMap((d) => readdirSync(at(`third_party/majarra-core/${d}`)).filter((f) => f.endsWith(".go") && !f.endsWith("_test.go")).sort().map((f) => `third_party/majarra-core/${d}/${f}`))];
  for (const f of list) h.update(f + "\n").update(readFileSync(at(f)));
  return h.digest("hex");
}
const wasmHash = () => createHash("sha256").update(readFileSync(new URL("najm.wasm.gz", dir))).digest("hex");

if (process.argv[2] === "check") {
  const bad = COPIES.filter(([from, to]) => !readFileSync(at(from)).equals(readFileSync(new URL(to, dir)))).map(([, to]) => to);
  const [src, out] = readFileSync(new URL("najm.wasm.txt", dir), "utf8").match(/[0-9a-f]{64}/g);
  if (src !== sources() || out !== wasmHash()) bad.push("najm.wasm.gz");
  if (bad.length) { console.error(`docs/online is out of step with the app: ${bad.join(", ")}. Run: node internal/online/build.mjs`); process.exit(1); }
  console.log("docs/online matches the app.");
  process.exit(0);
}

for (const [from, to] of COPIES) copyFileSync(at(from), new URL(to, dir));
const env = { ...process.env, GOTOOLCHAIN: GO, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" };
const tmp = mkdtempSync(join(tmpdir(), "najm-"));
execFileSync("go", ["build", "-trimpath", "-buildvcs=false", "-gcflags=all=-l", "-ldflags=-s -w -buildid=", "-o", join(tmp, "najm.wasm"), "./internal/online"], { cwd: at("."), env, stdio: "inherit" });
const raw = readFileSync(join(tmp, "najm.wasm"));
rmSync(tmp, { recursive: true });
writeFileSync(new URL("najm.wasm.gz", dir), gzipSync(raw, { level: 9 }));
const goroot = execFileSync("go", ["env", "GOROOT"], { env: { ...process.env, GOTOOLCHAIN: GO }, encoding: "utf8" }).trim();
copyFileSync(join(goroot, "lib/wasm/wasm_exec.js"), new URL("wasm_exec.js", dir));
writeFileSync(new URL("najm.wasm.txt", dir), `Written by internal/online/build.mjs.\nsources ${sources()}\nnajm.wasm.gz ${wasmHash()}\n`);

// The guide's examples, opened by name (online/#try-NAME).
const { examples } = JSON.parse(readFileSync(at("docs/guide/examples.json"), "utf8"));
const list = Object.fromEntries(examples.map(({ name, en, ar }) => {
  if (!/^[a-z0-9-]{1,40}$/.test(name) || !en) throw new Error("bad example: " + name);
  return [name, { en, ar }];
}));
writeFileSync(new URL("examples.js", dir), `// Written by internal/online/build.mjs from docs/guide/examples.json.\nexport default ${JSON.stringify(list, null, 1)};\n`);

// The example and its result go into the pages, so they show before anything loads.
const render = await load(dir);
const { draw } = await import(new URL("diagram.js", dir));
const same = (ink, list) => ({ cScale: list, cScaleLabel: list.map(() => ink) });
const LOOK = {
  light: { dark: false, bg: "#fefcf8", box: "#f0ebdf", side: "#f0ebdf", code: "#f0ebdf", ink: "#0e1626", muted: "#7e4f04", sets: same("#141414", ["#cfe0fb"]) },
  dark: { dark: true, bg: "#111724", box: "#141b2b", side: "#141b2b", code: "#141b2b", ink: "#efebe1", muted: "#f5b83d", sets: same("#ffffff", ["#1f4277"]) },
};
const esc = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");
async function picture(text, name, alt, up) {
  let size;
  for (const m of ["light", "dark"]) {
    const r = await draw(text, { ...LOOK[m], font: "Arial, sans-serif" });
    writeFileSync(new URL(`${name}-${m}.svg`, dir), r.svg);
    size = `width="${Math.ceil(r.width)}" height="${Math.ceil(r.height)}"`;
  }
  return `<picture><source media="(prefers-color-scheme: dark)" srcset="${up}${name}-dark.svg"><img src="${up}${name}-light.svg" ${size} alt="${esc(alt)}"></picture>`;
}
const PAGES = [
  { page: "docs/online/index.html", md: "internal/online/example.en.md", up: "", tail: "", trip: "A flowchart: is it sunny? Yes leads to Beach, no leads to Museum.", flow: "A flowchart. Internet is down, then restart the router, then a question: works now? Yes leads to Done, no leads to Call support." },
  { page: "docs/ar/online/index.html", md: "internal/online/example.ar.md", up: "../../online/", tail: "-ar", trip: "مخطط: هل الجو مشمس؟ نعم تؤدي إلى البحر، ولا تؤدي إلى المتحف.", flow: "مخطط خطوات: الإنترنت مقطوع، ثم أعد تشغيل الراوتر، ثم سؤال: هل عاد؟ نعم تؤدي إلى تم، ولا تؤدي إلى اتصل بالدعم." },
];
const fill = (html, name, value) => {
  const re = new RegExp(`(<!-- ${name} -->)[^]*?(<!-- /${name} -->)`);
  if (!re.test(html)) throw new Error("no place for " + name);
  return html.replace(re, (_, a, b) => a + value + b);
};
for (const p of PAGES) {
  const md = readFileSync(at(p.md), "utf8"), dirName = p.tail ? "rtl" : "ltr";
  let html = readFileSync(at(p.page), "utf8");
  const trip = await picture(/```mermaid\n([^]*?)```/.exec(md)[1], "trip" + p.tail, p.trip, p.up);
  const result = render(md).html.replace(/<pre><code class="language-mermaid">[^]*?<\/code><\/pre>/, `<figure class="diagram">${trip}</figure>`)
    .replace(/<(ul|ol) dir="auto">/g, `<$1 dir="${dirName}">`).replace(/<table>/g, `<table dir="${dirName}">`)
    .replace(/<input( checked="")?/g, (all, on) => `${all} aria-label="${p.tail ? (on ? "تمت" : "لم تتم") : on ? "Done" : "Not done"}"`);
  html = fill(html, "example", `<textarea id="text" dir="auto" spellcheck="false" writingsuggestions="false" autocapitalize="off" autocomplete="off" translate="no" aria-label="${p.tail ? "نص Markdown" : "Markdown text"}">\n${esc(md)}</textarea>`);
  html = fill(html, "result", result.trim());
  const flow = /<pre id="flow">```mermaid\n([^]*?)```<\/pre>/.exec(html)[1].replace(/&gt;/g, ">");
  html = fill(html, "flow", (await picture(flow, "flow" + p.tail, p.flow, p.up)).replace("<img ", '<img loading="lazy" decoding="async" '));
  writeFileSync(at(p.page), html);
}
console.log(`najm.wasm ${raw.length} bytes, ${readFileSync(new URL("najm.wasm.gz", dir)).length} packed`);
