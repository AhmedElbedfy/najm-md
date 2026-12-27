// The tools around a document: the formatting toolbar, the Edit, Split and
// Read switch, the divider, the counts in the status bar, zoom, find in page
// and print.
import { $, activeTab, ask, button, el, popup, store, toast } from "./base.js";
import * as ed from "./edit.js";

let hooks = null; // from app.js: redraw(tab)

// ---------- Edit, Split, Read ----------
// The last of Edit and Split the user chose is where editing starts.
export const alone = () => store.get("view", "split") === "edit";

export function setView(mode) {
  const t = activeTab();
  if (!t || t.locked) return;
  if (mode === "read") { ed.read(t); return; }
  store.set("view", mode);
  if (!ed.isEditing(t)) { ed.edit(t); return; }
  ed.fresh(t);
  hooks.redraw(t);
  ed.focus();
}

export function drawView(t) {
  const editing = ed.isEditing(t), now = editing ? (alone() ? "edit" : "split") : "read";
  $("view").hidden = t.locked;
  for (const m of ["edit", "split", "read"]) $("view-" + m).setAttribute("aria-pressed", String(m === now));
  $("main").classList.toggle("alone", editing && alone());
  if (editing) { drawTools(); drawCounts(); }
  $("counts").hidden = !editing;
}

// ---------- The divider ----------
const stacked = matchMedia("(max-width:800px)");
const LEAST = 240; // pixels for each side; 120 when they are stacked

function limits() {
  const size = stacked.matches ? $("panes").clientHeight : $("panes").clientWidth;
  const least = Math.min(50, ((stacked.matches ? 120 : LEAST) / Math.max(1, size)) * 100);
  return [least, 100 - least];
}
const split = () => Math.min(100, Math.max(0, Number(store.get("split", "50")) || 50));

function setSplit(percent, save) {
  const [least, most] = limits();
  const p = Math.round(Math.min(most, Math.max(least, percent)) * 10) / 10;
  $("panes").style.setProperty("--split", p + "%");
  const d = $("divider");
  d.setAttribute("aria-valuenow", Math.round(p));
  d.setAttribute("aria-valuemin", Math.round(least));
  d.setAttribute("aria-valuemax", Math.round(most));
  if (save) store.set("split", p);
}

function setupDivider() {
  const d = $("divider");
  const turn = () => { d.setAttribute("aria-orientation", stacked.matches ? "horizontal" : "vertical"); setSplit(split()); };
  stacked.addEventListener("change", turn);
  turn();
  let dragging = false;
  const at = (e) => {
    const r = $("panes").getBoundingClientRect();
    return stacked.matches ? ((e.clientY - r.top) / r.height) * 100 : ((e.clientX - r.left) / r.width) * 100;
  };
  d.addEventListener("pointerdown", (e) => {
    if (e.button !== 0) return;
    e.preventDefault(); // the cursor stays in the editor
    dragging = true;
    d.setPointerCapture(e.pointerId);
    d.classList.add("on");
  });
  d.addEventListener("pointermove", (e) => { if (dragging) setSplit(at(e)); });
  const stop = (e) => {
    if (!dragging) return;
    dragging = false;
    d.classList.remove("on");
    if (e.type === "pointerup" && Math.abs(at(e) - split()) > 0.2) setSplit(at(e), true);
  };
  d.addEventListener("pointerup", stop);
  d.addEventListener("lostpointercapture", stop);
  d.addEventListener("dblclick", () => setSplit(50, true));
  d.addEventListener("keydown", (e) => {
    const [least, most] = limits();
    const now = Math.min(most, Math.max(least, split()));
    const to = { ArrowLeft: now - 2, ArrowUp: now - 2, ArrowRight: now + 2, ArrowDown: now + 2, Home: least, End: most, Enter: 50 }[e.key];
    if (to === undefined || e.ctrlKey || e.altKey || e.metaKey) return;
    e.preventDefault();
    setSplit(to, true);
  });
}

// ---------- Formatting ----------
const HEADINGS = [["Heading 1", "h1"], ["Heading 2", "h2"], ["Heading 3", "h3"], ["Normal text", "text"]];
const headings = () => HEADINGS.map(([text, name]) => ({ text, run: () => ed.format(name) }));

function setupTools() {
  const bar = $("fmt");
  const all = [...bar.querySelectorAll("button")];
  // One Tab stop; the arrow keys move inside, as in every toolbar.
  const only = (b) => { for (const x of all) x.tabIndex = x === b ? 0 : -1; };
  only(all[0]);
  for (const b of all) {
    b.setAttribute("aria-label", b.title);
    b.addEventListener("focus", () => only(b));
    b.addEventListener("click", (e) => {
      if (b.dataset.do !== "heading") { ed.format(b.dataset.do); return; }
      e.stopPropagation();
      popup(headings(), b.getBoundingClientRect(), ed.focus);
    });
  }
  const one = $("fmt-menu");
  one.addEventListener("click", (e) => {
    e.stopPropagation();
    const rest = all.filter((b) => b.dataset.do !== "heading").map((b) => ({ text: b.title, run: () => ed.format(b.dataset.do) }));
    popup([...headings(), ...rest], one.getBoundingClientRect(), ed.focus);
  });
  for (const x of [bar, one]) x.addEventListener("mousedown", (e) => e.preventDefault()); // keeps the selection in the editor
  bar.addEventListener("keydown", (e) => {
    const i = all.indexOf(document.activeElement);
    const to = { ArrowRight: i + 1, ArrowLeft: i - 1, Home: 0, End: all.length - 1 }[e.key];
    if (to !== undefined) { e.preventDefault(); all[(to + all.length) % all.length].focus(); }
    if (e.key === "Escape") { e.preventDefault(); ed.focus(); }
  });
}
export function focusTools() {
  if ($("fmt-menu").offsetParent) $("fmt-menu").focus();
  else $("fmt").querySelector('[tabindex="0"]').focus();
}

function drawTools() {
  const now = ed.active();
  if (!now) return;
  for (const b of $("fmt").querySelectorAll("button")) b.setAttribute("aria-pressed", String(Boolean(now[b.dataset.do])));
}

// ---------- Counts ----------
const number = new Intl.NumberFormat("en-US");
const many = (n, one) => number.format(n) + " " + one + (n === 1 ? "" : "s");

function drawCounts() {
  const n = ed.info();
  if (!n) return;
  const picked = n.chars ? `${many(n.picked, "word")}, ${many(n.chars, "character")} selected` : "";
  $("counts").replaceChildren(...[picked, `Line ${number.format(n.line)}, column ${number.format(n.column)}`, many(n.words, "word")].filter(Boolean).map((x) => el("span", null, x)));
}

// selected runs when the cursor moves or the text changes, at most every 80 ms.
let due = 0;
export function selected() {
  due ||= setTimeout(() => { due = 0; if (ed.isEditing(activeTab())) { drawTools(); drawCounts(); } }, 80);
}

// ---------- Zoom ----------
const STEPS = [50, 67, 80, 90, 100, 110, 125, 150, 175, 200];
const zoomNow = () => { const z = Number(store.get("zoom", "100")); return STEPS.includes(z) ? z : 100; };

function setZoom(z) {
  const page = $("page"), at = page.scrollTop / Math.max(1, page.scrollHeight);
  document.documentElement.style.setProperty("--najm-zoom", z / 100);
  page.scrollTop = at * page.scrollHeight;
  store.set("zoom", z);
  $("zoom-now").textContent = z + "%";
  $("zoom-out").disabled = z === STEPS[0];
  $("zoom-in").disabled = z === STEPS[STEPS.length - 1];
  ed.measure();
}
export function zoom(step) { setZoom(step ? STEPS[Math.min(STEPS.length - 1, Math.max(0, STEPS.indexOf(zoomNow()) + step))] : 100); }

// ---------- Find in page ----------
// The same rules as the workspace search: any case, Arabic without vowel
// marks, and the forms of alef, yeh and teh marbuta count as one letter.
const same = new Map([..."\u0623\u0625\u0622\u0671"].map((c) => [c.charCodeAt(0), 0x627]).concat([[0x649, 0x64a], [0x629, 0x647]]));
function fold(c) {
  if (c < 128) return c >= 65 && c <= 90 ? c + 32 : c;
  if ((c >= 0x64b && c <= 0x652) || c === 0x670 || c === 0x640) return -1;
  const known = same.get(c);
  if (known !== undefined) return known;
  const low = String.fromCharCode(c).toLowerCase();
  const to = low.length === 1 ? low.charCodeAt(0) : c;
  same.set(c, to);
  return to;
}
const isSpace = (c) => c === 32 || (c >= 9 && c <= 13) || c === 0xa0;
function folded(s) {
  let out = "";
  for (let i = 0; i < s.length; i++) { const c = isSpace(s.charCodeAt(i)) ? 32 : fold(s.charCodeAt(i)); if (c >= 0 && !(c === 32 && out.endsWith(" "))) out += String.fromCharCode(c); }
  return out;
}

const BLOCK = "p,li,td,th,h1,h2,h3,h4,h5,h6,pre,blockquote,figure,div";
const SHOWN = 2000;  // marked on the page at once
const MOST = 99999;  // counted
let page = null;     // the page's text, made at the first search after it was drawn
let hits = [], size = 0, at = -1; // where they start, how long the words are, which one is current

// read makes one text of the page, so words split by bold or a link are found
// too. Where a block ends a zero stands, which nobody can type.
function read() {
  const nodes = [], starts = [];
  let total = 0;
  const walk = document.createTreeWalker($("doc"), NodeFilter.SHOW_TEXT, (n) => (n.parentElement.closest("button,.lang,.mermaid-note,[hidden]") ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT));
  for (let n = walk.nextNode(); n; n = walk.nextNode()) { nodes.push(n); starts.push(total); total += n.data.length; }
  const text = new Uint16Array(total + nodes.length), from = new Int32Array(total + nodes.length);
  let k = 0, block = null;
  nodes.forEach((n, i) => {
    const b = n.parentElement.closest(BLOCK);
    if (b !== block) { block = b; from[k] = starts[i]; text[k++] = 0; }
    const s = n.data;
    for (let j = 0; j < s.length; j++) {
      const raw = s.charCodeAt(j), c = isSpace(raw) ? 32 : fold(raw);
      if (c < 0 || (c === 32 && text[k - 1] === 32)) continue;
      from[k] = starts[i] + j;
      text[k++] = c;
    }
  });
  return { nodes, starts, from, text: new TextDecoder("utf-16le").decode(text.subarray(0, k)) };
}
function place(pos) {
  let a = 0, b = page.starts.length - 1;
  while (a < b) { const m = (a + b + 1) >> 1; if (page.starts[m] <= pos) a = m; else b = m - 1; }
  return [page.nodes[a], pos - page.starts[a]];
}
function rangeOf(i) {
  const x = document.createRange();
  x.setStart(...place(page.from[hits[i]]));
  const [n, o] = place(page.from[hits[i] + size - 1]);
  x.setEnd(n, o + 1);
  return x;
}

function search(go) {
  const want = folded($("find-text").value);
  page ||= read();
  hits = [];
  for (let i = want.trim() ? page.text.indexOf(want) : -1; i >= 0 && hits.length < MOST; i = page.text.indexOf(want, i + want.length)) hits.push(i);
  size = want.length;
  if (globalThis.Highlight) {
    CSS.highlights.delete("najm-find");
    CSS.highlights.delete("najm-find-now");
    if (hits.length) CSS.highlights.set("najm-find", new Highlight(...hits.slice(0, SHOWN).map((_, i) => rangeOf(i))));
  }
  if (!hits.length) at = -1;
  else if (go) { // the first one from where the user is looking
    const top = $("page").getBoundingClientRect().top;
    at = hits.findIndex((_, i) => i >= SHOWN || rangeOf(i).getBoundingClientRect().bottom > top);
    if (at < 0) at = 0;
  } else at = Math.min(Math.max(0, at), hits.length - 1);
  mark(go);
}
function mark(scroll) {
  $("find-count").textContent = !$("find-text").value.trim() ? "" : hits.length ? `${number.format(at + 1)} of ${number.format(hits.length)}${hits.length === MOST ? "+" : ""}` : "Not found";
  $("find").classList.toggle("none", Boolean($("find-text").value.trim()) && !hits.length);
  for (const id of ["find-next", "find-back"]) $(id).disabled = !hits.length;
  if (at < 0) return;
  const r = rangeOf(at);
  if (globalThis.Highlight) {
    const h = new Highlight(r);
    h.priority = 1;
    CSS.highlights.set("najm-find-now", h);
  }
  if (!scroll) return;
  r.startContainer.parentElement.closest("pre,table")?.scrollTo?.({ left: 0 });
  const box = r.getBoundingClientRect(), view = $("page").getBoundingClientRect();
  if (box.top < view.top + 20 || box.bottom > view.bottom - 20) $("page").scrollTop += box.top - view.top - view.height / 3;
  if (box.left < view.left || box.right > view.right) r.startContainer.parentElement.scrollIntoView({ block: "nearest", inline: "center" });
}
function step(n) { if (hits.length) { at = (at + n + hits.length) % hits.length; mark(true); } }

export const finding = () => !$("find").hidden;
export function openFind() {
  const t = activeTab();
  if (!t || t.locked) return;
  if (ed.isEditing(t) && (alone() || $("editor").contains(document.activeElement))) { ed.find(); return; }
  const picked = String(getSelection()).trim();
  if (picked && picked.length <= 100 && !picked.includes("\n")) $("find-text").value = picked;
  $("find").hidden = false;
  $("find-text").focus();
  $("find-text").select();
  search(true);
}
export function closeFind(quiet) {
  if (!finding()) return;
  $("find").hidden = true;
  CSS.highlights?.delete("najm-find");
  CSS.highlights?.delete("najm-find-now");
  page = null;
  hits = [];
  if (!quiet) $("page").focus();
}
// wipeFind is for a file that locks: what was searched can be part of its text.
export function wipeFind() { closeFind(true); $("find-text").value = ""; $("find-count").textContent = ""; }
// drawn tells that the page shows new text.
export function drawn() { page = null; if (finding()) search(false); }
export function findStep(n) { if (finding()) step(n); else openFind(); }

function setupFind() {
  let timer;
  $("find-text").addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(() => finding() && search(true), 120); });
  $("find").addEventListener("keydown", (e) => {
    if (e.key === "Escape") { e.preventDefault(); closeFind(); }
    else if (e.key === "Enter" && e.target === $("find-text")) { e.preventDefault(); step(e.shiftKey ? -1 : 1); }
  });
  $("find-next").addEventListener("click", () => step(1));
  $("find-back").addEventListener("click", () => step(-1));
  $("find-close").addEventListener("click", () => closeFind());
}

// ---------- Print ----------
export async function print() {
  const t = activeTab();
  if (!t) return;
  if (t.locked) { toast("Not printed", "Unlock the file first."); return; }
  if (t.encrypted) {
    const a = await ask({
      title: "Print a file that has a password?", body: "The paper isn't locked. Windows also keeps a readable copy while it prints, and so may the printer. Printing to a PDF makes a file anyone can open.",
      buttons: [{ text: "Cancel" }, { text: "Print", value: true, main: true }],
    });
    if (!a || t.locked) return;
  }
  await ed.fresh(t);
  white(true); // paper is white, whatever the window's colors are
  await hooks.whole();
  window.print();
  white(false);
}
let mode = null;
function white(on) {
  const d = document.documentElement.dataset;
  if (on === (mode !== null)) return;
  if (on) { mode = d.mjMode; d.mjMode = "light"; } else { d.mjMode = mode; mode = null; }
  hooks.recolor();
}

export function setup(h) {
  hooks = h;
  setupTools();
  setupDivider();
  setupFind();
  for (const m of ["edit", "split", "read"]) $("view-" + m).addEventListener("click", () => setView(m));
  $("zoom-in").addEventListener("click", () => zoom(1));
  $("zoom-out").addEventListener("click", () => zoom(-1));
  $("zoom-now").addEventListener("click", () => zoom(0));
  $("btn-more").addEventListener("click", (e) => {
    e.stopPropagation();
    popup([{ text: "Find\u2026", hint: "Ctrl+F", run: openFind }, { text: "Print\u2026", hint: "Ctrl+P", run: print }], $("btn-more").getBoundingClientRect(), () => $("btn-more").focus());
  });
  let turned = 0;
  $("panes").addEventListener("wheel", (e) => { // Ctrl and the wheel, or a pinch
    if (!e.ctrlKey) return;
    e.preventDefault();
    turned += e.deltaY;
    if (Math.abs(turned) < 40) return;
    zoom(turned < 0 ? 1 : -1);
    turned = 0;
  }, { passive: false });
  setZoom(zoomNow());
}
