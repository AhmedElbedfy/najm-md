// Tests for the formatting buttons and the counts: node test.mjs
// In the texts, ⟦ and ⟧ mark the selection and ¦ the cursor.
import { EditorState, EditorSelection } from "@codemirror/state";
import { history, undo } from "@codemirror/commands";
import { markdown } from "./markdown.js";
import * as f from "./format.js";
import { countWords, info, words } from "./count.js";

let bad = 0, n = 0;
const fail = (what, got, want) => { bad++; console.error(`FAIL ${what}\n  got  ${JSON.stringify(got)}\n  want ${JSON.stringify(want)}`); };
const same = (what, got, want) => { n++; if (JSON.stringify(got) !== JSON.stringify(want)) fail(what, got, want); };

function parse(s) {
  const a = s.search(/[⟦¦]/), text = s.replace(/[⟦⟧¦]/g, "");
  const b = s.includes("⟧") ? s.indexOf("⟧") - 1 : a;
  return EditorState.create({ doc: text, selection: EditorSelection.range(a, b), extensions: [markdown, history(), words, f.opened] });
}
function show(state) {
  const { from, to } = state.selection.main, d = state.doc.toString();
  return from === to ? d.slice(0, from) + "¦" + d.slice(from) : d.slice(0, from) + "⟦" + d.slice(from, to) + "⟧" + d.slice(to);
}
function run(cmd, s) {
  let state = parse(s);
  cmd({ state, dispatch: (tr) => { state = tr.state; } });
  same("words after " + s, state.field(words), countWords(state.doc.toString()));
  return state;
}
function check(name, cmd, from, want, again) {
  const s = run(cmd, from);
  same(`${name}: ${from}`, show(s), want);
  if (s.doc.toString() !== parse(from).doc.toString()) {
    let u = s;
    undo({ state: s, dispatch: (tr) => { u = tr.state; } });
    same(`${name} undone: ${from}`, u.doc.toString(), parse(from).doc.toString());
  }
  if (again) { let t = s; cmd({ state: s, dispatch: (tr) => { t = tr.state; } }); same(`${name} twice: ${from}`, show(t), again === true ? from : again); }
}
const bold = f.inline("bold"), italic = f.inline("italic"), code = f.inline("code");

check("bold", bold, "check the ⟦tunnel⟧ now", "check the **⟦tunnel⟧** now", true);
check("bold with spaces", bold, "check the⟦ tunnel ⟧now", "check the **⟦tunnel⟧** now".replace("the **⟦tunnel⟧** now", "the⟦ **tunnel** ⟧now"));
check("bold a word", bold, "check the tun¦nel now", "check the **tun¦nel** now", true);
check("bold with the marks selected", bold, "a ⟦**b**⟧ c", "a ⟦b⟧ c");
check("bold nothing", bold, "a ¦", "a **¦**", true);
check("bold at the end of a word", bold, "a word¦", "a **word¦**", true);
{ // Ctrl+B, type, Ctrl+B, type
  let s = parse("a ¦");
  const go = (tr) => { s = tr.state; };
  bold({ state: s, dispatch: go });
  for (const c of "wide words") s = s.update(s.replaceSelection(c), { userEvent: "input.type" }).state;
  bold({ state: s, dispatch: go });
  s = s.update(s.replaceSelection("!")).state;
  same("bold, typed, ended", show(s), "a **wide words**!¦");
}
check("bold in a word that is bold", bold, "**one t¦wo**", "one t¦wo");
check("bold over a bold part", bold, "⟦one **two** three⟧", "**⟦one two three⟧**", "⟦one two three⟧");
check("bold from inside bold", bold, "**one t⟦wo** three⟧", "**one t⟦wo three⟧**");
check("bold lines", bold, "⟦- one\n- two\n\nthree⟧", "⟦- **one**\n- **two**\n\n**three⟧**", true);
check("bold heading", bold, "⟦## Steps⟧", "⟦## **Steps⟧**", true);
check("bold Arabic", bold, "تأكد من ⟦عمل النفق⟧ الآن", "تأكد من **⟦عمل النفق⟧** الآن", true);
check("bold Arabic word", bold, "تأكد من الن¦فق الآن", "تأكد من **الن¦فق** الآن", true);
check("bold table", bold, "| a | b |\n|---|---|\n⟦| c | d |⟧", "| a | b |\n|---|---|\n⟦| **c** | **d** |⟧", true);
check("bold in code block", bold, "```\nset ⟦x⟧\n```", "```\nset ⟦x⟧\n```");
check("italic", italic, "a ⟦b⟧ c", "a *⟦b⟧* c", true);
check("italic in bold", italic, "a **⟦b⟧** c", "a ***⟦b⟧*** c", true);
check("bold in italic", bold, "a *⟦b⟧* c", "a ***⟦b⟧*** c", true);
check("italic underscore", italic, "a _⟦b⟧_ c", "a ⟦b⟧ c");
check("italic between bold marks", italic, "**¦**", "***¦***");
check("code", code, "run ⟦get system status⟧", "run `⟦get system status⟧`", true);
check("code with a backtick", code, "a ⟦b`c⟧", "a ``⟦b`c⟧``", true);
check("code at a backtick", code, "⟦`b⟧ c", "`` ⟦`b⟧ `` c", true);
check("heading", f.heading(2), "one\nst¦eps\ntwo", "one\n## st¦eps\ntwo", true);
check("heading at the start", f.heading(1), "¦", "# ¦", true);
check("other heading", f.heading(1), "### st¦eps", "# st¦eps");
check("no heading", f.heading(0), "### st¦eps", "st¦eps");
check("headings", f.heading(3), "⟦one\n\ntwo\n⟧x", "### ⟦one\n\n### two\n⟧x");
check("list", f.list, "⟦one\ntwo⟧", "- ⟦one\n- two⟧", true);
check("list from numbers", f.list, "⟦1. one\n2. two⟧", "⟦- one\n- two⟧");
check("list keeps levels", f.list, "⟦one\n  two\n\nthree⟧", "- ⟦one\n  - two\n\n- three⟧", true);
check("list before text", f.list, "on¦e\ntwo", "- on¦e\n\ntwo");
check("list on an empty line", f.list, "¦", "- ¦", true);
check("tasks off", f.list, "- [ ] on¦e", "on¦e");
check("quote", f.quote, "⟦one\n\ntwo⟧", "> ⟦one\n> \n> two⟧", true);
check("quote before text", f.quote, "on¦e\ntwo", "> on¦e\n\ntwo");
check("code block", f.codeBlock, "a\n⟦edit 1\nnext⟧\nb", "a\n```\n⟦edit 1\nnext⟧\n```\nb", true);
check("empty code block", f.codeBlock, "¦", "```\n¦\n```", true);
check("code block with a fence in it", f.codeBlock, "⟦a\n```\nb⟧", "````\n⟦a\n```\nb⟧\n````", true);
check("code block, whole lines", f.codeBlock, "⟦a\nb\n⟧c", "```\n⟦a\nb⟧\n```\nc");
check("link", f.link, "see ⟦the notes⟧.", "see [the notes](⟦address⟧).");
check("link from an address", f.link, "see ⟦https://example.com/a⟧", "see [⟦text⟧](https://example.com/a)");
check("new link", f.link, "see ¦", "see [⟦text⟧](address)");
check("link again", f.link, "see [the no¦tes](a.md)", "see [the notes](⟦a.md⟧)");
check("table", f.table, "one¦\ntwo", "one\n\n| ⟦Column 1⟧ | Column 2 | Column 3 |\n| --- | --- | --- |\n|  |  |  |\n|  |  |  |\n\ntwo");
check("table in an empty file", f.table, "¦", "| ⟦Column 1⟧ | Column 2 | Column 3 |\n| --- | --- | --- |\n|  |  |  |\n|  |  |  |");

same("active", f.active(parse("- **on¦e** two")), { block: false, bold: true, italic: false, code: false, heading: 0, list: true, quote: false, link: false });
same("active in code", f.active(parse("```\n# x¦\n```")), { block: true, bold: false, italic: false, code: false, heading: 0, list: false, quote: false, link: false });

// Words.
for (const [s, want] of [["", 0], ["one", 1], ["don't stop 192.0.2.1", 3], ["--- | :-: |", 0], ["**bold** _it_", 2], ["a\u00a0b\nc\td", 4],
  ["تأكّد من عمل النَّفق، ثم سجّل النتيجة.", 7], ["كلمة\u200fأخرى", 1], ["التكلفة ٢٥٠ جنيهًا", 3], ["𝒜 😀 x", 2]]) same("words in " + s, countWords(s), want);
same("info", info(parse("one two\nab😀⟦cd ef⟧")), { line: 2, column: 9, words: 4, picked: 2, chars: 5 });

// Random edits: the running count must always equal a full count.
let seed = 7;
const rnd = (k) => (seed = (seed * 48271) % 2147483647) % k;
const bits = ["a", " ", "\n", "bc d", "النفق ", "--", " x ", "\u00a0", "😀", "1.2"];
let s = EditorState.create({ doc: "start here\nand go on", extensions: [words] });
for (let i = 0; i < 4000; i++) {
  const changes = [];
  let at = 0;
  for (let k = rnd(3); k >= 0; k--) { const from = at + rnd(s.doc.length - at + 1), to = Math.min(s.doc.length, from + rnd(6)); changes.push({ from, to, insert: rnd(3) ? bits[rnd(bits.length)] : "" }); at = to; }
  s = s.update({ changes }).state;
  if (s.field(words) !== countWords(s.doc.toString())) { fail("running count at step " + i, s.field(words), countWords(s.doc.toString())); break; }
  if (s.doc.length > 400) s = s.update({ changes: { from: 0, to: 300 } }).state;
}
n++;

// Speed on a file near Najm's limit. Generous, so a slow machine passes.
const big = EditorState.create({ doc: "word كلمة 192.0.2.1\n".repeat(330000), extensions: [words] });
const t = performance.now();
let b = big;
for (let i = 0; i < 200; i++) b = b.update({ changes: { from: 3000000 + i, insert: "x" } }).state;
const each = (performance.now() - t) / 200;
n++;
if (each > 5) fail("typing in a large file, ms for each key", each, "below 5");

console.log(`${n} checks, ${bad} failed; one key in a ${(big.doc.length / 1e6).toFixed(1)} million character file: ${each.toFixed(2)} ms`);
process.exit(bad ? 1 : 0);
