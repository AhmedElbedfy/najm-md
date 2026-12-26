// Najm window script. Plain JavaScript, no build step, no third-party code.
// The page never sends file paths to Go: it only knows tab IDs.
import { Call, Events, Window } from "/wails/runtime.js";

const SVC = "github.com/AhmedElbedfy/najm-md/internal/viewer.API.";
const api = (method, ...args) => Call.ByName(SVC + method, ...args);

const $ = (id) => document.getElementById(id);
const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
};

// The Windows title bar and taskbar don't follow document.title by themselves.
function setTitle(text) {
  document.title = text;
  Window.SetTitle(text).catch(() => {});
}

const state = { tabs: new Map(), order: [], active: null, scroll: new Map() };

// ---------- Tabs ----------
function addTab(tab, activate = true) {
  if (!tab || !tab.id) return;
  if (!state.tabs.has(tab.id)) state.order.push(tab.id);
  state.tabs.set(tab.id, tab);
  if (activate) show(tab.id);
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
    if (t.locked) b.append(el("span", "lk", "\u{1F512}"));
    b.append(el("span", "t", t.name));
    const x = el("button", "x", "\u00d7");
    x.title = "Close (Ctrl+W)";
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

function closeTab(id) {
  if (!state.tabs.has(id)) return;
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
  setTitle("Najm");
  drawTabs();
}

function show(id) {
  const t = state.tabs.get(id);
  if (!t) return;
  if (state.active && state.active !== id) state.scroll.set(state.active, $("page").scrollTop);
  state.active = id;
  drawTabs();
  setTitle((t.title || t.name) + " \u2013 Najm");
  $("empty").hidden = true;
  if (t.locked) {
    $("doc").hidden = true;
    $("locked").hidden = false;
    $("toc").replaceChildren();
  } else {
    $("locked").hidden = true;
    renderDoc(t);
  }
  drawStatus(t);
  $("page").scrollTop = state.scroll.get(id) || 0;
}

function renderDoc(t) {
  // DOMParser builds an inert document: nothing in it loads or runs.
  const parsed = new DOMParser().parseFromString("<body>" + (t.html || "") + "</body>", "text/html");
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
      if (m[1] === "mermaid") {
        const n = el("p", "mermaid-note", "Mermaid diagrams are shown as text for now.");
        pre.after(n);
      }
    }
    const c = el("button", "copy", "Copy");
    c.type = "button";
    pre.append(c);
  }

  const doc = $("doc");
  doc.replaceChildren(...Array.from(body.childNodes).map((n) => document.adoptNode(n)));
  doc.hidden = false;
  loadImages(t.id, doc);
  drawToc(t);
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
      img.title = "Picture not shown: only PNG, JPEG, GIF and WebP files from this folder load.";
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

// ---------- Status ----------
function fmtSize(n) {
  if (n < 1024) return n + " B";
  if (n < 1048576) return (n / 1024).toFixed(1) + " KB";
  return (n / 1048576).toFixed(1) + " MB";
}
function drawStatus(t) {
  const s = $("status");
  s.replaceChildren();
  const p = el("span", "path", t.path);
  p.title = t.path;
  s.append(p, el("span", null, fmtSize(t.size)));
  if (t.modified) s.append(el("span", null, "Modified " + new Date(t.modified).toLocaleString()));
  if (!t.locked) s.append(el("span", null, "Rendered in " + t.renderMs.toFixed(1) + " ms"));
  if (t.remoteImages) s.append(el("span", "warn", t.remoteImages + " web picture(s) not loaded"));
}

// ---------- Links ----------
const dlgLink = $("dlg-link");
function confirmOpen(url) {
  $("link-url").textContent = url;
  dlgLink.returnValue = "";
  dlgLink.showModal();
  dlgLink.addEventListener("close", function onClose() {
    dlgLink.removeEventListener("close", onClose);
    if (dlgLink.returnValue === "open") api("OpenExternal", url).catch((e) => toast("Could not open link", e));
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

// ---------- Toasts ----------
function toast(title, detail) {
  const t = el("div", "toast");
  t.setAttribute("role", "alert");
  t.append(el("b", null, title));
  const msg = detail && (detail.message || String(detail));
  if (msg) t.append(el("span", null, msg));
  $("toasts").append(t);
  setTimeout(() => t.remove(), 6000);
}

// ---------- Theme ----------
const store = {
  get: (k, d) => { try { return localStorage.getItem("najm." + k) || d; } catch { return d; } },
  set: (k, v) => { try { localStorage.setItem("najm." + k, v); } catch {} },
};
function applyTheme() {
  document.documentElement.dataset.mjTheme = store.get("theme", "night");
  document.documentElement.dataset.mjMode = store.get("mode", "auto");
}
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
  const cur = store.get("theme", "night");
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
  state.scroll.set(id, $("page").scrollTop);
  try { addTab(await api("Reload", id)); } catch (e) { toast("Could not reload", e); }
}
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
    $("help-facts").textContent = `Najm ${info.version}. This window was ready ${info.startupMs.toFixed(0)} ms after Najm started.`;
  } catch {}
  $("dlg-help").showModal();
}

$("btn-open").addEventListener("click", openDialog);
$("btn-toc").addEventListener("click", toggleToc);
$("btn-theme").addEventListener("click", () => { markTheme(); $("dlg-theme").showModal(); });
$("btn-help").addEventListener("click", help);

document.addEventListener("keydown", (e) => {
  const ctrl = e.ctrlKey || e.metaKey;
  const k = e.key.toLowerCase();
  if (ctrl && k === "o") { e.preventDefault(); openDialog(); }
  else if (ctrl && k === "w") { e.preventDefault(); if (state.active) closeTab(state.active); }
  else if (ctrl && e.key === "Tab") { e.preventDefault(); cycle(e.shiftKey ? -1 : 1); }
  else if (ctrl && /^[1-9]$/.test(e.key)) { e.preventDefault(); const id = state.order[Number(e.key) - 1]; if (id) show(id); }
  else if (e.key === "F5" || (ctrl && k === "r")) { e.preventDefault(); reload(); } // never reload the page itself
  else if (ctrl && e.key === "\\") { e.preventDefault(); toggleToc(); }
  else if (e.key === "F1") { e.preventDefault(); help(); }
  else if ((e.altKey && (e.key === "ArrowLeft" || e.key === "ArrowRight")) || e.key === "BrowserBack" || e.key === "BrowserForward") e.preventDefault();
  else if (ctrl && (k === "p" || k === "s" || k === "u" || k === "j" || k === "h")) e.preventDefault(); // browser print, save, source, downloads, history
});

// ---------- Events from Go ----------
Events.On("najm:opened", (ev) => addTab(ev.data));
Events.On("najm:focus", (ev) => show(ev.data));
Events.On("najm:error", (ev) => toast("Could not open " + (ev.data?.name || "file"), ev.data?.message));

// ---------- Start ----------
applyTheme();
if (store.get("toc", "1") === "0") toggleToc();
buildThemeDialog();
api("Ready").then((st) => {
  for (const t of st.tabs || []) addTab(t, false);
  if (state.order.length) show(state.order[state.order.length - 1]);
  else showEmpty();
  for (const p of st.problems || []) toast("Could not open " + p.name, p.message);
}).catch((e) => toast("Najm could not start", e));
