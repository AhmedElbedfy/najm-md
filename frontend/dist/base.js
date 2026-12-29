// Shared by app.js, edit.js, lock.js and side.js: calls to Go, small helpers,
// messages and questions. The page never sends paths to Go, only IDs.
import { Call, Window } from "/wails/runtime.js";

const SVC = "github.com/AhmedElbedfy/najm-md/internal/viewer.API.";
export const api = (method, ...args) => Call.ByName(SVC + method, ...args);

export const $ = (id) => document.getElementById(id);
export const el = (tag, cls, text) => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
};
export const button = (cls, text, onClick, label) => {
  const b = el("button", cls, text);
  b.type = "button";
  if (label) { b.title = label; b.setAttribute("aria-label", label); }
  if (onClick) b.addEventListener("click", onClick);
  return b;
};

// Open tabs: id -> what Go sent, plus "ed" while a tab is being edited.
export const state = { tabs: new Map(), order: [], active: null, scroll: new Map() };
export const activeTab = () => state.tabs.get(state.active);

// document.title stays "Najm": the browser engine writes page titles into its
// own history file, and a title is part of the text.
export function setTitle(text) {
  Window.SetTitle(text).catch(() => {});
}

export const store = {
  get: (k, d) => { try { return localStorage.getItem("najm." + k) || d; } catch { return d; } },
  set: (k, v) => { try { localStorage.setItem("najm." + k, v); } catch {} },
};

// Go sends errors as JSON text or an Error; the user needs only the sentence.
export function message(e) {
  let m = e && (e.message || String(e));
  try { m = JSON.parse(m).message || m; } catch {}
  return m ? m[0].toUpperCase() + m.slice(1) : "";
}

export function toast(title, detail, good) {
  const t = el("div", good ? "toast good" : "toast");
  t.setAttribute("role", "alert");
  t.append(el("b", null, title));
  const msg = message(detail);
  if (msg) t.append(el("span", null, msg));
  $("toasts").append(t);
  setTimeout(() => t.remove(), good ? 3500 : 8000);
}

export function when(iso) {
  const d = new Date(iso);
  const day = d.toDateString() === new Date().toDateString() ? "Today" : d.toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
  return day + " " + d.toLocaleTimeString(undefined, { hour: "2-digit", minute: "2-digit" });
}
export function fmtSize(n) {
  if (n < 1024) return n + " B";
  if (n < 1048576) return (n / 1024).toFixed(1) + " KB";
  return (n / 1048576).toFixed(1) + " MB";
}

// ask shows a question and resolves with the value of the pressed button, or
// null for Cancel and Esc. Questions wait for each other. The first button
// is the safe one and gets the focus, unless there is a field.
let last = Promise.resolve();
let closing = 0;
export function ask(opt) {
  const round = closing;
  const p = last.then(() => new Promise((resolve) => {
    if (round !== closing) { resolve(null); return; } // Najm locked while this one waited
    const d = el("dialog", "dlg" + (opt.wide ? " wide" : ""));
    const f = el("form");
    const h = el("h2", null, opt.title);
    h.id = "ask-title";
    d.setAttribute("aria-labelledby", h.id);
    f.append(h);
    for (const b of [].concat(opt.body || [])) f.append(typeof b === "string" ? el("p", null, b) : b);
    const row = el("div", "row");
    let value = null;
    for (const b of opt.buttons) {
      const x = button("btn" + (b.main ? "" : " ghost") + (b.danger ? " danger" : ""), b.text);
      if (b.main) x.type = "submit";
      else x.addEventListener("click", () => { value = b.value ?? null; d.close(); });
      if (b.id) x.id = b.id;
      row.append(x);
    }
    f.append(row);
    f.addEventListener("submit", (e) => {
      e.preventDefault();
      const main = opt.buttons.find((b) => b.main);
      const v = opt.read ? opt.read() : main?.value;
      if (v === undefined) return; // not filled in yet
      value = v;
      d.close();
    });
    d.append(f);
    d.addEventListener("close", () => { d.remove(); resolve(value); });
    document.body.append(d);
    d.showModal();
    const field = f.querySelector("input:not([type=radio]),select");
    (field || row.firstElementChild).focus();
    if (field?.select) field.select();
  }));
  last = p.catch(() => {});
  return p;
}

// closeDialogs answers every question with Cancel and closes every window in
// the window, because Najm is locking.
export function closeDialogs() {
  closing++;
  for (const d of [...document.querySelectorAll("dialog[open]")].reverse()) d.close();
}

export function field(label, value) {
  const l = el("label", "field");
  const i = el("input");
  i.type = "text";
  i.value = value || "";
  i.spellcheck = false;
  i.autocomplete = "off";
  i.maxLength = 180;
  i.dir = "auto";
  l.append(el("span", null, label), i);
  return [l, i];
}

// popup opens a small menu at a place on the screen. Esc gives the focus back.
let leave = null;
export function closePopup() { $("menu").hidden = true; }
export function popup(items, at, back) {
  const m = $("menu");
  leave = back;
  m.replaceChildren(...items.map((x) => {
    const b = button(x.cls || "", x.text, () => { closePopup(); x.run(); });
    b.setAttribute("role", "menuitem");
    if (x.hint) b.append(el("kbd", null, x.hint));
    return b;
  }));
  m.hidden = false;
  m.style.left = Math.max(8, Math.min(at.left, innerWidth - m.offsetWidth - 8)) + "px";
  m.style.top = Math.max(8, Math.min(at.bottom, innerHeight - m.offsetHeight - 8)) + "px";
  m.firstElementChild.focus();
}
document.addEventListener("click", closePopup);
document.addEventListener("keydown", (e) => {
  const m = $("menu");
  if (m.hidden) return;
  const items = [...m.children], i = items.indexOf(document.activeElement);
  if (e.key === "Escape" || e.key === "Tab") { closePopup(); leave?.(); }
  else if (e.key === "ArrowDown") items[(i + 1) % items.length].focus();
  else if (e.key === "ArrowUp") items[(i - 1 + items.length) % items.length].focus();
  else if (e.key === "Home") items[0].focus();
  else if (e.key === "End") items[items.length - 1].focus();
  else return;
  e.preventDefault();
  e.stopPropagation();
}, true);

// diffView draws a comparison from Go.
export function diffView(d) {
  const box = el("div", "diff");
  box.tabIndex = 0;
  box.setAttribute("role", "region");
  box.setAttribute("aria-label", "Differences");
  if (!d.lines?.length) { box.append(el("p", "muted", "No difference.")); return box; }
  for (const l of d.lines) {
    if (l.op === "gap") { box.append(el("div", "gap", "\u22ef")); continue; }
    const r = el("div", l.op);
    r.append(el("span", "n", l.old || ""), el("span", "n", l.new || ""), el("span", "s", { add: "+", del: "\u2212", same: " " }[l.op]));
    const t = el("span", "x", l.text || " ");
    t.dir = "auto";
    r.append(t);
    box.append(r);
  }
  if (d.truncated) box.append(el("div", "gap", "More differences are not shown."));
  return box;
}
