// The sidebar: workspace tree, search, favorites, recent files and trash.
// Files and folders are known here by ID and name only.
import { $, activeTab, api, ask, button, el, field, fmtSize, state, store, toast, when } from "./base.js";
import { askSecrets, isDirty, textOf } from "./edit.js";

let hooks = null;  // from app.js: addTab(tab), find(words)
let space = { dir: "", nodes: [], recent: [], favorites: [], templates: [] };
let kids = new Map(); // folder ID -> its nodes, sorted
let nodes = new Map();
const closed = new Set(JSON.parse(store.get("closed", "[]"))); // folder names below the top, kept as tree positions
let current = null; // the tree row that has the keyboard

export function setup(h) {
  hooks = h;
  $("search").addEventListener("input", () => { clearTimeout(timer); timer = setTimeout(find, 150); });
  $("search").addEventListener("keydown", (e) => {
    if (e.key === "Escape") { e.stopPropagation(); $("search").value = ""; find(); }
    if (e.key === "Enter") { e.preventDefault(); $("results").querySelector("button")?.click(); }
  });
  $("btn-new").addEventListener("click", () => newFile(""));
  $("btn-folder").addEventListener("click", () => newFolder(""));
  $("btn-space").addEventListener("click", spaceDialog);
  $("btn-trash").addEventListener("click", trashDialog);
  for (const id of ["setup-suggested", "setup-suggested-2"]) $(id).addEventListener("click", suggested);
  for (const id of ["setup-pick", "setup-pick-2"]) $(id).addEventListener("click", pick);
  $("tree").addEventListener("keydown", treeKeys);
  // However a row got the focus (a screen reader too), a redraw keeps it there.
  $("tree").addEventListener("focusin", (e) => { current = e.target.closest(".node")?.dataset.id ?? current; });
  document.addEventListener("click", closeMenu);
}
let timer;

const names = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });

export async function refresh() {
  try { space = await api("Workspace"); } catch (e) { toast("The workspace could not be listed", e); return; }
  nodes = new Map(space.nodes.map((n) => [n.id, n]));
  kids = new Map([["", []]]);
  for (const n of space.nodes) {
    if (!kids.has(n.parent)) kids.set(n.parent, []);
    kids.get(n.parent).push(n);
  }
  for (const l of kids.values()) l.sort((a, b) => Boolean(b.dir) - Boolean(a.dir) || names.compare(a.name, b.name));
  const on = Boolean(space.dir);
  $("space").hidden = !on;
  $("setup").hidden = on;
  $("setup-card").hidden = on;
  $("space-name").textContent = space.name;
  $("btn-space").title = space.dir;
  for (const x of document.querySelectorAll(".suggested")) x.textContent = space.suggested;
  draw();
  drawPlaces();
  if ($("search").value.trim()) find();
}
export const hasSpace = () => Boolean(space.dir);

// place names a folder by where it is, so it stays open or closed between runs.
function where(n) { const p = []; for (let x = n; x; x = nodes.get(x.parent)) p.unshift(x.name); return p.join("/"); }

function draw() {
  const tree = $("tree");
  const had = tree.contains(document.activeElement);
  tree.replaceChildren();
  const active = activeTab();
  const add = (parent, level) => {
    for (const n of kids.get(parent) || []) {
      const open = n.dir && !closed.has(where(n));
      const r = el("div", "node" + (n.dir ? " dir" : ""));
      r.setAttribute("role", "treeitem");
      r.setAttribute("aria-level", level);
      r.setAttribute("aria-label", n.name);
      r.tabIndex = -1;
      r.dataset.id = n.id;
      r.style.paddingInlineStart = 6 + (level - 1) * 14 + "px";
      if (n.dir) r.setAttribute("aria-expanded", String(open));
      r.append(el("span", "ico", n.dir ? (open ? "\u25be" : "\u25b8") : n.locked ? "\u{1F512}" : ""));
      const name = el("span", "nm", n.dir ? n.name : n.name.replace(/\.(md|markdown|md\.enc)$/i, ""));
      name.dir = "auto";
      name.title = n.name;
      r.append(name, button("more", "\u22ef", (e) => { e.stopPropagation(); menu(n, e.currentTarget.getBoundingClientRect()); }, "Actions for " + n.name));
      if (active && active.inWorkspace && active.node === n.id) r.setAttribute("aria-selected", "true");
      r.addEventListener("click", () => { current = n.id; n.dir ? toggle(n) : openNode(n.id); });
      r.addEventListener("contextmenu", (e) => { e.preventDefault(); menu(n, { left: e.clientX, bottom: e.clientY }); });
      tree.append(r);
      if (open) add(n.id, level + 1);
    }
  };
  add("", 1);
  if (!tree.children.length) tree.append(el("p", "muted pad", "Nothing here yet. Make your first file with New."));
  if (space.truncated) tree.append(el("p", "warn pad", "This folder is very large. Najm shows the first 20,000 items."));
  const row = [...tree.children].find((r) => r.dataset.id === current) || tree.querySelector(".node");
  if (row) { row.tabIndex = 0; if (had) row.focus(); }
}

// mark finds the active tab in the tree by its place, so Go sends no paths.
export function mark() {
  const t = activeTab();
  if (t?.inWorkspace && space.dir) {
    const rel = t.path.slice(space.dir.length).replace(/^[\\/]+/, "").split(/[\\/]/);
    let id = "";
    for (const part of rel) id = (kids.get(id) || []).find((n) => n.name === part)?.id ?? null;
    t.node = id;
  }
  draw();
}

function toggle(n) {
  const w = where(n);
  closed.has(w) ? closed.delete(w) : closed.add(w);
  store.set("closed", JSON.stringify([...closed].slice(-500)));
  draw();
}

async function openNode(id, words) {
  try {
    if (innerWidth <= 800) $("main").classList.add("no-side"); // it covers the document there
    hooks.addTab(await api("OpenNode", id));
    if (words) hooks.find(words);
    return true;
  } catch (e) { toast("Could not open", e); return false; }
}

function treeKeys(e) {
  const row = e.target.closest(".node");
  if (!row || e.target !== row) return;
  const n = nodes.get(row.dataset.id);
  const rows = [...$("tree").querySelectorAll(".node")];
  const i = rows.indexOf(row);
  const go = (r) => { if (r) { row.tabIndex = -1; r.tabIndex = 0; r.focus(); current = r.dataset.id; } };
  const open = row.getAttribute("aria-expanded");
  const k = e.key;
  if (k === "ArrowDown") go(rows[i + 1]);
  else if (k === "ArrowUp") go(rows[i - 1]);
  else if (k === "Home") go(rows[0]);
  else if (k === "End") go(rows.at(-1));
  else if (k === "ArrowRight") open === "false" ? toggle(n) : go(rows[i + 1]);
  else if (k === "ArrowLeft") open === "true" ? toggle(n) : go(rows.find((r) => r.dataset.id === n.parent));
  else if (k === "Enter" || k === " ") n.dir ? toggle(n) : openNode(n.id);
  else if (k === "F2") rename(n);
  else if (k === "Delete") remove(n);
  else if (k === "ContextMenu" || (e.shiftKey && k === "F10")) menu(n, row.getBoundingClientRect());
  else return;
  e.preventDefault();
  e.stopPropagation();
}

// ---------- Menu and changes ----------
function closeMenu() { $("menu").hidden = true; }
function menu(n, at) {
  const m = $("menu");
  current = n.id;
  m.replaceChildren();
  const item = (text, f, cls) => { const b = button(cls || "", text, () => { closeMenu(); f(); }); b.setAttribute("role", "menuitem"); m.append(b); };
  if (n.dir) {
    item("New file here", () => newFile(n.id));
    item("New folder here", () => newFolder(n.id));
  } else {
    item("Open", () => openNode(n.id));
    if (!n.locked) item("Lock with a password\u2026", async () => { if (await openNode(n.id)) hooks.lock(); });
  }
  item("Rename", () => rename(n));
  item("Move to\u2026", () => move(n));
  item(n.dir ? "Delete empty folder" : "Delete", () => remove(n), "danger");
  m.hidden = false;
  m.style.left = Math.min(at.left, innerWidth - m.offsetWidth - 8) + "px";
  m.style.top = Math.min(at.bottom, innerHeight - m.offsetHeight - 8) + "px";
  m.firstElementChild.focus();
}
document.addEventListener("keydown", (e) => {
  const m = document.getElementById("menu");
  if (m.hidden) return;
  const items = [...m.children], i = items.indexOf(document.activeElement);
  if (e.key === "Escape") closeMenu();
  else if (e.key === "ArrowDown") items[(i + 1) % items.length].focus();
  else if (e.key === "ArrowUp") items[(i - 1 + items.length) % items.length].focus();
  else return;
  e.preventDefault();
  e.stopPropagation();
}, true);

async function change(what, f) {
  try { await f(); await refresh(); mark(); return true; } catch (e) { toast(what, e); return false; }
}

export async function newFile(folder) {
  if (!hasSpace()) { showSide(true); $("setup-suggested").focus(); return; }
  const [l, input] = field("Name", "");
  const set = el("div", "tpls");
  set.setAttribute("role", "radiogroup");
  set.setAttribute("aria-label", "Start with");
  for (const [i, t] of space.templates.entries()) {
    const o = el("label", "tpl");
    const r = el("input");
    r.type = "radio"; r.name = "tpl"; r.value = t.id; r.checked = i === 0;
    const x = el("span");
    x.append(el("b", null, t.name), el("small", null, t.hint));
    o.append(r, x);
    set.append(o);
  }
  const lock = el("label", "check");
  const on = el("input");
  on.type = "checkbox";
  lock.append(on, el("span", null, "Lock it with a password before I type anything"));
  const v = await ask({
    title: folder ? "New file in " + nodes.get(folder).name : "New file", body: [l, set, lock],
    buttons: [{ text: "Cancel" }, { text: "Create", main: true }],
    read: () => (input.value.trim() ? [input.value, set.querySelector(":checked").value, on.checked] : undefined),
  });
  if (!v) return;
  let tab;
  if (await change("Could not make the file", async () => { tab = await api("NewFile", folder, v[0], v[1]); })) {
    hooks.addTab(tab, !v[2]);
    if (v[2] && (await hooks.lock())) hooks.edit();
  }
}
async function newFolder(parent) {
  const [l, input] = field("Name", "");
  const v = await ask({ title: parent ? "New folder in " + nodes.get(parent).name : "New folder", body: l, buttons: [{ text: "Cancel" }, { text: "Create", main: true }], read: () => input.value.trim() || undefined });
  if (v) change("Could not make the folder", () => api("NewFolder", parent, v));
}
async function rename(n) {
  const [l, input] = field("New name", n.name);
  const p = ask({ title: "Rename " + n.name, body: l, buttons: [{ text: "Cancel" }, { text: "Rename", main: true }], read: () => input.value.trim() || undefined });
  setTimeout(() => { if (!n.dir) input.setSelectionRange(0, n.name.replace(/\.(md|markdown|md\.enc)$/i, "").length); });
  const v = await p;
  if (v && v !== n.name) change("Could not rename", () => api("Rename", n.id, v));
}
async function move(n) {
  const l = el("label", "field");
  const s = el("select");
  const add = (id, text) => { const o = el("option", null, text); o.value = id || "top"; o.disabled = id === n.parent; s.append(o); };
  add("", space.name + " (top)");
  const walk = (id, depth) => {
    for (const k of kids.get(id) || []) if (k.dir && k.id !== n.id) { add(k.id, "\u2003".repeat(depth) + k.name); walk(k.id, depth + 1); }
  };
  walk("", 1);
  const first = [...s.options].find((o) => !o.disabled);
  if (!first) { toast("There is no other folder", "Make a folder first."); return; }
  first.selected = true;
  l.append(el("span", null, "Folder"), s);
  const v = await ask({ title: "Move " + n.name, body: l, buttons: [{ text: "Cancel" }, { text: "Move", main: true }], read: () => s.value });
  if (v) change("Could not move", () => api("Move", n.id, v === "top" ? "" : v));
}
async function remove(n) {
  const a = await ask({
    title: `Delete ${n.name}?`,
    body: n.dir ? "Only an empty folder can be deleted." : "It goes to Najm's trash on this PC, and you can restore it for 30 days.",
    buttons: [{ text: "Cancel" }, { text: "Delete", value: true, main: true, danger: true }],
  });
  if (a) change("Not deleted", () => api("Delete", n.id));
}

// ---------- Workspace folder ----------
async function suggested() {
  await change("Could not set up the workspace", () => api("SuggestedWorkspace"));
  if (hasSpace()) showSide(true);
}
async function pick() {
  let ok = false;
  await change("This folder can't be the workspace", async () => { ok = await api("PickWorkspace"); });
  if (ok && hasSpace()) showSide(true);
}
async function spaceDialog() {
  const a = await ask({
    title: "Workspace", body: [el("p", "mono", space.dir), "Najm shows the Markdown files in this folder and its subfolders. They stay ordinary files that any program can open."],
    buttons: [{ text: "Close" }, { text: "Stop using it", value: "none" }, { text: "Change folder\u2026", value: "pick", main: true }],
  });
  if (a === "pick") pick();
  if (a === "none") change("Could not close the workspace", () => api("CloseWorkspace"));
}

export function showSide(on) {
  $("main").classList.toggle("no-side", !on);
  $("btn-side").setAttribute("aria-pressed", String(on));
  store.set("side", on ? "1" : "0");
}

// saveCopy puts the active document, with unsaved changes, into the workspace.
export async function saveCopy(t) {
  if (!t) return;
  if (!hasSpace()) { showSide(true); toast("Choose a workspace first", "Then you can keep a copy of this file there."); return; }
  const edited = isDirty(t);
  let keepSecrets = false;
  try {
    for (;;) {
      if (t.ed) await t.ed.queue;
      const r = await api("SaveToWorkspace", t.id, edited ? textOf(t) : "", edited, keepSecrets);
      if (r.kind === "secrets") {
        const a = await askSecrets(r.findings);
        if (a !== "keep") { if (a) toast("Nothing copied", "Use a placeholder by saving the file first, or edit the text."); return; }
        keepSecrets = true;
        continue;
      }
      if (edited) hooks.dropped(t);
      hooks.addTab(r.tab);
      await refresh();
      mark();
      toast("Saved to your workspace", (edited ? "Your changes are in the copy; the original is as it was." : r.tab.name) + (t.html?.includes("<img") ? " Pictures are not copied." : ""), true);
      return;
    }
  } catch (e) { toast("Not copied", e); }
}

// ---------- Recent and favorites ----------
function drawPlaces() {
  for (const [id, list] of [["favorites", space.favorites], ["recent", space.recent]]) {
    const box = $(id);
    box.replaceChildren();
    $(id + "-box").hidden = !list.length;
    for (const p of list) {
      const r = el("div", "place");
      const b = button("nm", p.name, async () => {
        try { hooks.addTab(await api("OpenPlace", p.id)); } catch (e) { toast("Could not open " + p.name, e); }
      });
      b.title = p.dir;
      b.append(el("small", null, p.dir.split(/[\\/]/).pop()));
      r.append(b, button("more", "\u00d7", () => change("Could not remove", () => api("ForgetPlace", p.id)), "Remove " + p.name + " from the lists"));
      box.append(r);
    }
  }
}

// ---------- Search ----------
export async function find() {
  const q = $("search").value.trim();
  const box = $("results");
  $("tree").hidden = Boolean(q);
  $("places").hidden = Boolean(q);
  box.hidden = !q;
  if (!q) { box.replaceChildren(); return; }
  let hits;
  try { hits = await api("Search", q); } catch (e) { toast("Search failed", e); return; }
  if ($("search").value.trim() !== q) return;
  box.replaceChildren(el("p", "muted pad", hits.length === 0 ? "Nothing found." : hits.length === 1 ? "1 file" : hits.length + (hits.length === 100 ? " files or more" : " files")));
  for (const h of hits) {
    const n = nodes.get(h.id);
    if (!n) continue;
    const marked = h.rows.flatMap((r) => r.parts.filter((p) => p.hit).map((p) => p.text));
    const b = button("hit", null, () => openNode(n.id, marked));
    const name = el("b", null, (n.locked ? "\u{1F512} " : "") + n.name);
    name.dir = "auto";
    b.append(name);
    for (const r of h.rows) {
      const line = el("span", "ln");
      line.dir = "auto";
      for (const p of r.parts) line.append(p.hit ? el("mark", null, p.text) : p.text);
      b.append(line);
    }
    box.append(b);
  }
}

// ---------- Trash ----------
async function trashDialog() {
  const d = $("dlg-trash");
  const fill = async () => {
    const items = await api("Trash");
    const box = $("trash-list");
    box.replaceChildren();
    if (!items.length) box.append(el("p", "muted", "The trash is empty."));
    for (const it of items) {
      const r = el("div", "titem");
      const x = el("div");
      const name = el("b", null, it.name);
      name.dir = "auto";
      x.append(name, el("small", null, (it.unsaved ? "Unsaved text, " : "Deleted ") + when(it.deleted) + ", " + fmtSize(it.size)), el("small", "mono", it.path));
      const back = button("btn", "Restore", async () => {
        try {
          const t = await api("TrashRestore", it.id);
          await refresh();
          d.close();
          hooks.addTab(t);
          toast("Restored " + t.name, "", true);
        } catch (e) { toast("Not restored", e); }
      }, "Restore " + it.name);
      const gone = button("btn ghost danger", "Delete now", async () => {
        d.close();
        const a = await ask({ title: `Delete ${it.name} for good?`, body: "It can't come back after this.", buttons: [{ text: "Cancel" }, { text: "Delete for good", value: true, main: true, danger: true }] });
        if (a) try { await api("TrashDelete", it.id); } catch (e) { toast("Not deleted", e); }
        await fill();
        d.showModal();
      }, "Delete " + it.name + " for good");
      r.append(x, back, gone);
      box.append(r);
    }
  };
  try { await fill(); d.showModal(); } catch (e) { toast("The trash can't be shown", e); }
}
