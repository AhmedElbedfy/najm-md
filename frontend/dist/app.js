// Najm window script: tabs, the read view and the start. Plain JavaScript
// with no build step. edit.js holds editing, side.js the sidebar, lock.js files
// with a password, base.js what they share. The page never sends file paths to Go: it only knows IDs.
import { Events } from "/wails/runtime.js";
import { $, activeTab, api, ask, button, el, fmtSize, message, setTitle, state, store, toast } from "./base.js";
import * as diagrams from "./diagrams.js";
import * as ed from "./edit.js";
import { icon, label } from "./icons.js";
import * as lk from "./lock.js";
import * as side from "./side.js";
import * as tools from "./tools.js";

// ---------- Tabs ----------
function addTab(tab, activate = true, edit = false) {
  if (!tab || !tab.id) return;
  if (!state.tabs.has(tab.id)) state.order.push(tab.id);
  merge(tab);
  if (activate) show(tab.id);
  else drawTabs();
  if (edit) ed.edit(state.tabs.get(tab.id));
}

// merge updates what is known about a tab and keeps its editor.
function merge(tab) {
  const t = state.tabs.get(tab.id);
  if (t) { const unsaved = tab.unsaved && !t.ed; Object.assign(t, tab, { unsaved }); }
  else state.tabs.set(tab.id, tab);
}

// redraw shows a tab's new state, if it is on screen.
function redraw(t) {
  if (t.locked) forgetText(); // also when another tab is on top
  if (state.active === t.id) show(t.id);
  else drawTabs();
}

function drawTabs() {
  const bar = $("tabs");
  bar.replaceChildren();
  for (const id of state.order) {
    const t = state.tabs.get(id);
    const b = el("div", "tab");
    b.setAttribute("role", "tab");
    b.setAttribute("aria-selected", String(id === state.active));
    b.tabIndex = 0;
    b.title = t.path;
    if (t.encrypted) { const k = el("span", "lk"); k.append(icon(t.locked ? "lock" : "unlock", 14)); k.title = t.locked ? "Locked" : "Locked file, open now"; k.setAttribute("role", "img"); k.setAttribute("aria-label", k.title); b.append(k); }
    if (ed.isDirty(t) || t.unsaved) { const d = el("span", "dot", "\u25cf"); d.title = "Not saved"; b.append(d); }
    b.append(el("span", "t", t.name));
    const x = el("button", "x");
    x.append(icon("x", 14));
    x.title = "Close (Ctrl+W)";
    x.type = "button";
    x.setAttribute("aria-label", "Close " + t.name);
    x.addEventListener("click", (e) => { e.stopPropagation(); closeTab(id); });
    b.append(x);
    b.addEventListener("click", () => show(id));
    b.addEventListener("auxclick", (e) => { if (e.button === 1) { e.preventDefault(); closeTab(id); } });
    b.addEventListener("keydown", (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); show(id); } });
    bar.append(b);
    if (id === state.active) b.scrollIntoView({ block: "nearest", inline: "nearest" });
  }
}

async function closeTab(id) {
  const t = state.tabs.get(id);
  if (!t || t.closing) return;
  t.closing = true;
  if (ed.isDirty(t)) show(id);
  const go = await ed.mayClose(t);
  t.closing = false;
  if (go) forget(id);
}

// forgetText drops what can hold text of a locked file besides its own tab:
// the drawn diagrams and the words last looked for.
function forgetText() { tools.wipeFind(); diagrams.wipe(); }

function forget(id) {
  if (!state.tabs.has(id)) return;
  if (state.tabs.get(id).encrypted) forgetText();
  if (id === state.active) ed.park();
  const i = state.order.indexOf(id);
  state.order.splice(i, 1);
  state.tabs.delete(id);
  state.scroll.delete(id);
  api("Close", id).catch(() => {});
  if (state.active === id) {
    state.active = null;
    const next = state.order[Math.min(i, state.order.length - 1)];
    if (next) show(next); else showEmpty();
  } else drawTabs();
}

function cycle(step) {
  if (state.order.length < 2) return;
  const i = state.order.indexOf(state.active);
  show(state.order[(i + step + state.order.length) % state.order.length]);
}

// ---------- Showing a document ----------
function showEmpty() {
  $("empty").hidden = false;
  $("doc").hidden = true;
  $("locked").hidden = true;
  $("toc").replaceChildren();
  $("status").replaceChildren();
  $("docbar").hidden = true;
  $("notes").replaceChildren();
  $("main").classList.remove("editing");
  $("main").classList.add("no-doc");
  $("doc").replaceChildren();
  $("counts").hidden = true;
  forgetText();
  lk.card(null);
  setTitle("Najm");
  drawTabs();
  side.mark();
}

function show(id) {
  const t = state.tabs.get(id);
  if (!t) return;
  if (state.active && state.active !== id) state.scroll.set(state.active, $("page").scrollTop);
  state.active = id;
  drawTabs();
  setTitle((ed.isDirty(t) ? "\u25cf " : "") + (t.encrypted ? t.name : t.title || t.name) + " \u2013 Najm"); // a locked file's title is part of its text
  $("empty").hidden = true;
  const editing = ed.isEditing(t);
  $("main").classList.remove("no-doc");
  $("main").classList.toggle("editing", editing);
  if (editing) ed.place(t); else ed.park();
  drawDocbar(t);
  drawNotes(t);
  lk.card(t);
  if (t.locked) {
    $("doc").hidden = true;
    $("doc").replaceChildren(); // its text must not stay in the page
    tocObserver?.disconnect();
    CSS.highlights?.delete("najm-hit");
    forgetText();
    $("locked").hidden = false;
    $("toc").replaceChildren();
  } else {
    $("locked").hidden = true;
    renderDoc(t);
  }
  drawStatus(t);
  $("page").scrollTop = state.scroll.get(id) || 0;
  side.mark();
}

// A preview arrived for the text being edited.
function preview(t) {
  if (state.active !== t.id) return;
  const top = $("page").scrollTop;
  renderDoc(t);
  $("page").scrollTop = top;
}

function drawDocbar(t) {
  $("docbar").hidden = false;
  const editing = ed.isEditing(t), dirty = ed.isDirty(t);
  tools.drawView(t);
  $("btn-more").hidden = t.locked;
  $("btn-toc").hidden = editing || t.locked;
  $("btn-lock").hidden = t.locked;
  label($("btn-lock"), t.encrypted ? "Lock now" : "Lock\u2026");
  $("btn-lock").title = t.encrypted ? "Close this file with its password (Ctrl+L)" : "Lock this file with a password (Ctrl+L)";
  $("btn-pass").hidden = !lk.isOpen(t);
  $("btn-save").hidden = !t.ed;
  $("btn-save").disabled = !dirty;
  $("btn-discard").hidden = !dirty;
  $("btn-star").setAttribute("aria-pressed", String(t.starred));
  $("btn-star").title = t.starred ? "Remove from favorites" : "Add to favorites";
  $("btn-history").hidden = t.locked && !t.held;
  $("btn-copy").hidden = t.inWorkspace || t.damaged;
}

// Bars above the document: unsaved text from last time, changes on disk.
function drawNotes(t) {
  const box = $("notes");
  box.replaceChildren();
  const note = (text, ...buttons) => { const n = el("div", "note"); n.setAttribute("role", "status"); n.append(el("span", null, text), ...buttons); box.append(n); };
  if (t.unsaved && !t.ed && !t.locked) note("Najm kept text you typed here but didn't save.", button("btn", "Continue with it", () => ed.restore(t)), button("btn ghost", "Discard", () => ed.discard(t)));
  if (t.disk && ed.isDirty(t)) note("This file changed on disk. Saving will show you the difference.");
  else if (t.gone) note("This file is no longer there. It was deleted, renamed or moved outside Najm.");
  if (ed.isDirty(t) && !ed.isEditing(t)) note("You are reading text that isn't saved yet.", button("btn", "Save", () => ed.save(t)));
}

function renderDoc(t) {
  // DOMParser builds an inert document: nothing in it loads or runs.
  const shown = t.ed?.html || t;
  const parsed = new DOMParser().parseFromString("<body>" + (shown.html || "") + "</body>", "text/html");
  const body = parsed.body;

  for (const img of body.querySelectorAll("img")) {
    const src = img.getAttribute("src") || "";
    img.removeAttribute("srcset");
    if (src.startsWith("data:image/")) continue; // already inline, raster only (checked by majarra-core)
    img.removeAttribute("src");
    img.dataset.najmSrc = src;
  }
  for (const span of body.querySelectorAll(".mj-remote-image")) {
    const url = span.getAttribute("data-remote-src");
    if (!url) continue;
    const b = el("button", null, "Open in browser");
    b.type = "button";
    b.dataset.url = url;
    span.append(b);
  }
  for (const pre of body.querySelectorAll("pre")) {
    const code = pre.querySelector("code");
    const m = code && /language-([\w+-]+)/.exec(code.className || "");
    if (m) {
      pre.classList.add("has-lang");
      pre.prepend(el("span", "lang", m[1]));
    }
    const c = el("button", "copy", "Copy");
    c.type = "button";
    pre.append(c);
  }

  // The browser gives a list or table no direction of its own, so in Arabic
  // the bullets, boxes and columns would stay on the left. It goes by its first letter.
  for (const e of body.querySelectorAll("ul, ol, table, blockquote")) {
    const letter = /\p{L}/u.exec(e.textContent);
    if (letter) e.dir = /[\u0590-\u08ff\ufb1d-\ufdff\ufe70-\ufefc]/.test(letter[0]) ? "rtl" : "ltr";
  }

  const doc = $("doc");
  doc.replaceChildren(...Array.from(body.childNodes).map((n) => document.adoptNode(n)));
  doc.hidden = false;
  loadImages(t.id, doc);
  diagrams.draw(doc);
  drawToc(shown);
  tools.drawn();
}

async function loadImages(id, root) {
  for (const img of root.querySelectorAll("img[data-najm-src]")) {
    const src = img.dataset.najmSrc;
    try {
      const url = await api("Image", id, src);
      if (state.active !== id) return;
      img.src = url;
    } catch {
      img.classList.add("missing");
      img.title = "Picture not shown: only PNG, JPEG, GIF and WebP files from this folder, or from your workspace, load.";
    }
  }
}

// ---------- Contents ----------
let tocObserver = null;
function drawToc(t) {
  const toc = $("toc");
  toc.replaceChildren();
  if (tocObserver) tocObserver.disconnect();
  const hs = t.headings || [];
  if (!hs.length) { toc.append(el("div", "none", "No headings")); return; }
  const links = new Map();
  for (const h of hs) {
    const a = el("a", "l" + h.level, h.text);
    a.dir = "auto";
    a.title = h.text;
    a.addEventListener("click", () => scrollToId(h.id));
    toc.append(a);
    links.set(h.id, a);
  }
  tocObserver = new IntersectionObserver((entries) => {
    for (const e of entries) {
      if (e.isIntersecting) {
        for (const a of links.values()) a.classList.remove("on");
        links.get(e.target.id)?.classList.add("on");
      }
    }
  }, { root: $("page"), rootMargin: "0px 0px -75% 0px" });
  for (const id of links.keys()) {
    const target = document.getElementById(id);
    if (target) tocObserver.observe(target);
  }
}

function scrollToId(id) {
  const target = document.getElementById(id);
  if (target && $("doc").contains(target)) target.scrollIntoView({ block: "start" });
}

// find scrolls to the first of the words and marks them all for a moment.
function find(words) {
  if (!globalThis.Highlight || !words.length) return;
  const want = [...new Set(words.map((w) => w.toLowerCase()))];
  const ranges = [];
  const walk = document.createTreeWalker($("doc"), NodeFilter.SHOW_TEXT);
  for (let n = walk.nextNode(); n && ranges.length < 500; n = walk.nextNode()) {
    const low = n.data.toLowerCase();
    if (low.length !== n.data.length) continue;
    for (const w of want) for (let i = low.indexOf(w); i >= 0; i = low.indexOf(w, i + w.length)) {
      const x = document.createRange();
      x.setStart(n, i);
      x.setEnd(n, i + w.length);
      ranges.push(x);
    }
  }
  if (!ranges.length) return;
  ranges.sort((x, y) => x.compareBoundaryPoints(Range.START_TO_START, y));
  CSS.highlights.set("najm-hit", new Highlight(...ranges));
  ranges[0].startContainer.parentElement.scrollIntoView({ block: "center" });
  clearTimeout(find.timer);
  find.timer = setTimeout(() => CSS.highlights.delete("najm-hit"), 15000);
}

// ---------- Status ----------
function drawStatus(t) {
  const s = $("status");
  s.replaceChildren();
  const p = el("span", "path", t.path);
  p.title = t.path;
  s.append(p, el("span", null, fmtSize(t.size)));
  if (t.modified) s.append(el("span", null, "Modified " + new Date(t.modified).toLocaleString()));
  if (t.ed) s.append(el("span", null, t.ed.crlf ? "Windows line endings" : "Unix line endings"));
  if (t.ed?.mixed) s.append(el("span", "warn", "Mixed line endings: saving makes them the same"));
  if (lk.isOpen(t)) s.append(el("span", null, lk.statusText()));
  if (!t.locked && !t.ed) s.append(el("span", null, "Rendered in " + t.renderMs.toFixed(1) + " ms"));
  if (t.remoteImages) s.append(el("span", "warn", t.remoteImages + " web picture(s) not loaded"));
}

// ---------- Links ----------
const dlgLink = $("dlg-link");
function confirmOpen(url) {
  const id = state.active;
  $("link-url").textContent = url;
  dlgLink.returnValue = "";
  dlgLink.showModal();
  dlgLink.addEventListener("close", function onClose() {
    dlgLink.removeEventListener("close", onClose);
    if (dlgLink.returnValue === "open") api("OpenExternal", id, url).catch((e) => toast("Could not open link", e));
  });
}

$("doc").addEventListener("click", async (e) => {
  const copy = e.target.closest(".copy");
  if (copy) {
    const code = copy.parentElement.querySelector("code");
    try {
      await navigator.clipboard.writeText(code ? code.innerText : "");
      copy.textContent = "Copied";
      setTimeout(() => (copy.textContent = "Copy"), 1200);
    } catch { toast("Copy failed", "The clipboard is not available."); }
    return;
  }
  const remote = e.target.closest(".mj-remote-image button");
  if (remote) { confirmOpen(remote.dataset.url); return; }
  const a = e.target.closest("a");
  if (!a) return;
  e.preventDefault(); // the window never navigates
  const href = a.getAttribute("href") || "";
  if (!href || !state.active) return;
  try {
    const r = await api("Link", state.active, href);
    if (r.kind === "anchor") scrollToId(r.target);
    else if (r.kind === "external") confirmOpen(r.target);
    else if (r.kind === "doc" && r.tab) addTab(r.tab);
    else toast("Link not opened", r.reason || "This link is not allowed.");
  } catch (err) { toast("Link not opened", err); }
});
// Middle-click and drag of links must not navigate or open windows either.
document.addEventListener("auxclick", (e) => { if (e.target.closest("a")) e.preventDefault(); });
document.addEventListener("dragstart", (e) => { if (e.target.closest && e.target.closest("a, img")) e.preventDefault(); });
window.open = () => null;

// ---------- Theme ----------
function applyTheme() {
  document.documentElement.dataset.mjTheme = store.get("theme", "plain");
  document.documentElement.dataset.mjMode = store.get("mode", "auto");
  recolor();
}
// recolor draws the diagrams again, in the colors the page has now.
function recolor() {
  const t = activeTab();
  if (!t || t.locked || !$("doc").querySelector(".diagram")) return;
  const top = $("page").scrollTop;
  renderDoc(t);
  $("page").scrollTop = top;
}
matchMedia("(prefers-color-scheme:dark)").addEventListener("change", recolor);
async function buildThemeDialog() {
  let themes = [];
  try { themes = await (await fetch("themes.json")).json(); } catch {}
  const box = $("themes");
  box.replaceChildren();
  for (const th of themes) {
    const o = el("div", "theme-opt");
    o.setAttribute("role", "radio");
    o.tabIndex = 0;
    o.dataset.id = th.id;
    const sw = el("span", "sw");
    sw.style.background = `linear-gradient(135deg, ${th.brand} 55%, ${th.accent} 55%)`;
    const txt = el("span");
    txt.append(el("b", null, th.name), el("small", null, th.feel));
    o.append(sw, txt);
    const pick = () => { store.set("theme", th.id); applyTheme(); markTheme(); };
    o.addEventListener("click", pick);
    o.addEventListener("keydown", (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); pick(); } });
    box.append(o);
  }
  markTheme();
}
function markTheme() {
  const cur = store.get("theme", "plain");
  for (const o of $("themes").children) o.setAttribute("aria-checked", String(o.dataset.id === cur));
  for (const r of document.querySelectorAll('input[name="mode"]')) r.checked = r.value === store.get("mode", "auto");
}
for (const r of document.querySelectorAll('input[name="mode"]')) {
  r.addEventListener("change", () => { store.set("mode", r.value); applyTheme(); });
}

// ---------- Buttons and keys ----------
async function openDialog() {
  try {
    const tabs = await api("OpenDialog");
    for (const t of tabs || []) addTab(t);
  } catch (e) { toast("Could not open", e); }
}
async function reload() {
  if (!state.active) return;
  const id = state.active;
  if (ed.isDirty(activeTab())) { toast("Not reloaded", "Save or discard your changes first."); return; }
  state.scroll.set(id, $("page").scrollTop);
  if (activeTab().ed) return ed.onDisk([id]);
  try { addTab(await api("Reload", id)); } catch (e) { toast("Could not reload", e); }
}
function toggleEdit() {
  const t = activeTab();
  if (t) ed.isEditing(t) ? ed.read(t) : ed.edit(t);
}
function toggleSide() { side.showSide($("main").classList.contains("no-side")); }
function toggleToc() {
  const m = $("main");
  m.classList.toggle("no-toc");
  const on = !m.classList.contains("no-toc");
  $("btn-toc").setAttribute("aria-pressed", String(on));
  store.set("toc", on ? "1" : "0");
}
async function help() {
  try {
    const info = await api("Info");
    $("help-logdir").textContent = info.logDir || "(log is off)";
    $("help-datadir").textContent = info.dataDir || "(not available)";
    $("help-facts").textContent = `Najm ${info.version}. This window was ready ${info.startupMs.toFixed(0)} ms after Najm started.`;
  } catch {}
  $("dlg-help").showModal();
}

$("btn-open").addEventListener("click", openDialog);
$("btn-toc").addEventListener("click", toggleToc);
$("btn-side").addEventListener("click", toggleSide);
// A click on the bar leaves the cursor in the editor, so typing can go on.
$("docbar").addEventListener("mousedown", (e) => e.preventDefault());
$("btn-save").addEventListener("click", () => ed.save(activeTab()));
$("btn-discard").addEventListener("click", () => ed.discard(activeTab()));
$("btn-history").addEventListener("click", () => ed.historyDialog(activeTab()));
$("btn-copy").addEventListener("click", () => side.saveCopy(activeTab()));
$("btn-star").addEventListener("click", async () => {
  const t = activeTab();
  try { merge(await api("Star", t.id, !t.starred)); redraw(t); side.refresh(); } catch (e) { toast("Favorites unchanged", e); }
});
for (const b of document.querySelectorAll("dialog [data-close]")) b.addEventListener("click", () => b.closest("dialog").close());
$("btn-defaults").addEventListener("click", () => api("DefaultApps").catch((e) => toast("Windows settings didn't open", e)));
async function settings() { markTheme(); await lk.settings(); $("dlg-settings").showModal(); }
$("btn-settings").addEventListener("click", settings);
$("btn-lock").addEventListener("click", () => lk.lockFile(activeTab()));
$("btn-pass").addEventListener("click", () => lk.passwordDialog(activeTab()));
$("btn-log").addEventListener("click", () => { $("dlg-settings").close(); lk.logDialog(); });
$("log-kind").addEventListener("change", lk.drawLog);
$("log-find").addEventListener("input", lk.drawLog);
$("btn-help").addEventListener("click", help);
// The licenses are a file inside najm.exe, read when someone asks for them.
$("help-licenses").addEventListener("toggle", async () => {
  const pre = $("help-licenses").querySelector("pre");
  if (pre.textContent) return;
  try { pre.textContent = await (await fetch("licenses.txt")).text(); } catch { pre.textContent = "They are in LICENSES.txt, in Najm's zip."; }
});

document.addEventListener("keydown", (e) => {
  const ctrl = e.ctrlKey || e.metaKey;
  const k = e.key.toLowerCase();
  const dlg = [...document.querySelectorAll("dialog[open]")].pop();
  if (dlg) {
    // A question is open: Esc answers "Cancel" (WebView2 leaves that to the
    // page), and the browser's own keys stay off.
    if (e.key === "Escape" && !e.isComposing) { e.preventDefault(); dlg.close(); }
    if (e.key === "F5" || (ctrl && /^[rpsujhotnw]$/.test(k))) e.preventDefault();
  } else if (e.key === "Escape" && !e.defaultPrevented && ed.isEditing(activeTab())) { e.preventDefault(); ed.read(activeTab()); }
  else if (ctrl && e.shiftKey && k === "e") { e.preventDefault(); toggleSide(); }
  else if (ctrl && e.shiftKey && k === "f") { e.preventDefault(); side.showSide(true); $("search").focus(); }
  else if (ctrl && !e.shiftKey && k === "f") { if (!e.defaultPrevented) { e.preventDefault(); tools.openFind(); } }
  else if (e.key === "F3" || (ctrl && k === "g")) { if (!e.defaultPrevented) { e.preventDefault(); tools.findStep(e.shiftKey ? -1 : 1); } }
  else if (ctrl && k === "p") { e.preventDefault(); tools.print(); }
  else if (ctrl && !e.altKey && (e.key === "+" || e.key === "=" || e.code === "NumpadAdd")) { e.preventDefault(); tools.zoom(1); }
  else if (ctrl && !e.altKey && (e.key === "-" || e.code === "NumpadSubtract")) { e.preventDefault(); tools.zoom(-1); }
  else if (ctrl && !e.altKey && (e.key === "0" || e.code === "Numpad0")) { e.preventDefault(); tools.zoom(0); }
  else if (e.altKey && e.key === "F10" && ed.isEditing(activeTab())) { e.preventDefault(); tools.focusTools(); }
  else if (ctrl && k === "e") { e.preventDefault(); toggleEdit(); }
  else if (ctrl && k === "s") { e.preventDefault(); if (activeTab()?.ed) ed.save(activeTab()); }
  else if (ctrl && e.shiftKey && k === "l") { e.preventDefault(); lk.lockAll(); }
  else if (ctrl && k === "l") { e.preventDefault(); const t = activeTab(); if (t) t.locked ? lk.focusCard() : lk.lockFile(t); }
  else if (ctrl && k === ",") { e.preventDefault(); settings(); }
  else if (ctrl && k === "n") { e.preventDefault(); side.newFile(""); }
  else if (ctrl && k === "o") { e.preventDefault(); openDialog(); }
  else if (ctrl && k === "w") { e.preventDefault(); if (state.active) closeTab(state.active); }
  else if (ctrl && e.key === "Tab") { e.preventDefault(); cycle(e.shiftKey ? -1 : 1); }
  else if (ctrl && /^[1-9]$/.test(e.key)) { e.preventDefault(); const id = state.order[Number(e.key) - 1]; if (id) show(id); }
  else if (e.key === "F5" || (ctrl && k === "r")) { e.preventDefault(); reload(); } // never reload the page itself
  else if (ctrl && e.key === "\\") { e.preventDefault(); toggleToc(); }
  else if (e.key === "F1") { e.preventDefault(); help(); }
  else if ((e.altKey && (e.key === "ArrowLeft" || e.key === "ArrowRight")) || e.key === "BrowserBack" || e.key === "BrowserForward") e.preventDefault();
  else if (ctrl && (k === "u" || k === "j" || k === "h")) e.preventDefault(); // browser source, downloads, history
});

// ---------- Events from Go ----------
Events.On("najm:opened", (ev) => addTab(ev.data));
Events.On("najm:focus", (ev) => show(ev.data));
Events.On("najm:tab", (ev) => { const t = state.tabs.get(ev.data.id); if (!t) return;
  if (ev.data.locked && t.ed) ed.forget(t);
  merge(ev.data);
  redraw(t);
  if (t.locked) side.find();
});
Events.On("najm:lock", (ev) => lk.auto(ev.data));
Events.On("najm:gone", (ev) => forget(ev.data));
Events.On("najm:disk", (ev) => ed.onDisk(ev.data));
Events.On("najm:tree", () => side.refresh().then(side.mark));
Events.On("najm:quit", () => ed.quit());
window.addEventListener("focus", () => api("CheckDisk").then(ed.onDisk, () => {}));
Events.On("najm:error", (ev) => trouble(ev.data || {}));
function trouble(p) {
  if (p.notice) ask({ title: p.name, body: p.message, buttons: [{ text: "OK", value: true, main: true }] });
  else toast("Could not open " + (p.name || "file"), p.message);
}

// ---------- Start ----------
applyTheme();
tools.setup({ redraw, recolor, whole: () => diagrams.ready($("doc")) });
const lock = () => lk.lockFile(activeTab());
ed.setup({ redraw, preview, merge, selected: tools.selected, alone: tools.alone, lock: lk.lockFile, focusCard: lk.focusCard });
lk.setup({ redraw, merge, concealed: side.find, opened: side.find, renamed: side.refresh, status: () => activeTab() && drawStatus(activeTab()) });
lk.settings();
side.setup({ lock, edit: () => ed.edit(activeTab()), addTab: (t, edit) => { addTab(t, true, edit); side.refresh().then(side.mark); }, find, dropped: (t) => { ed.forget(t); t.unsaved = false; } });
if (store.get("toc", "1") === "0") toggleToc();
api("Ready").then((st) => {
  for (const t of st.tabs || []) addTab(t, false);
  if (state.order.length) show(state.order[state.order.length - 1]);
  else showEmpty();
  side.refresh().then(() => {
    side.showSide(side.hasSpace() && store.get("side", "1") === "1");
    side.mark();
  });
  (st.problems || []).forEach(trouble);
}).catch((e) => toast("Najm could not start", e)).finally(buildThemeDialog); // what the first screen doesn't need waits
