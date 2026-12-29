// Editing: the editor beside a live preview, saving, unsaved text and history.
import { $, api, ask, button, diffView, el, fmtSize, message, state, toast, when } from "./base.js";

let cm = null;       // the editor, loaded at the first edit
let shown = null;    // the tab whose text is in it
let hooks = null;    // from app.js: redraw(tab), preview(tab), merge(tab), selected(), alone()
let rev = 0;         // grows with every change, so Go can tell newer text from older

export function setup(h) { hooks = h; }

async function load() {
  if (cm) return cm;
  const { create } = await import("./vendor/editor.js");
  cm = create($("editor-host"), {
    onChange: () => shown && changed(shown),
    onSelect: () => shown && hooks.selected(),
    onScroll: () => { if (shown) $("page").scrollTop = cm.ratio() * ($("page").scrollHeight - $("page").clientHeight); },
  });
  return cm;
}

export const isEditing = (t) => Boolean(t?.ed?.open);
export const isDirty = (t) => Boolean(t?.ed?.dirty);
export const textOf = (t) => (t === shown && cm ? cm.text() : t.ed.state.doc.toString());

// What the toolbar, the status bar and zoom need from the editor.
export const format = (name) => { if (shown) cm.format(name); };
export const active = () => (shown ? cm.active() : null);
export const info = () => (shown ? cm.info() : null);
export const find = () => { if (shown) { cm.focus(); cm.find(); } };
export const focus = () => { if (shown) cm.focus(); };
export const measure = () => cm?.measure();

// park keeps the cursor and undo steps of the tab that leaves the screen.
export function park() {
  if (shown?.ed && cm) shown.ed.state = cm.current();
  shown = null;
}

// forget drops a tab's editor with its text and undo steps.
export function forget(t) {
  if (t.ed) clearTimeout(t.ed.timer);
  if (t === shown) shown = null;
  if (cm && !shown) cm.show(cm.state("")); // the editor keeps the last text even while it is hidden
  t.ed = null;
}

// place puts a tab's text on screen.
export function place(t) {
  if (shown === t) return;
  park();
  cm.show(t.ed.state);
  shown = t;
}

function begin(t, e) {
  t.ed = { open: true, dirty: false, saved: e.text, state: cm.state(e.text), crlf: e.crlf, mixed: e.mixed, html: null, rev, queue: Promise.resolve() };
}

export async function edit(t) {
  if (!t) return;
  if (t.locked) { hooks.focusCard(); return; }
  try {
    await load();
    if (t.ed) t.ed.open = true;
    else if (t.unsaved) {
      const a = await ask({
        title: "Continue with your unsaved text?", body: "Najm kept text you typed in " + t.name + " but didn't save.",
        buttons: [{ text: "Cancel" }, { text: "Start from the file", value: "file" }, { text: "Continue with it", value: "text", main: true }],
      });
      if (!a) return;
      if (a === "text") return restore(t);
      if (!(await discard(t))) return;
      begin(t, await api("Edit", t.id));
    } else begin(t, await api("Edit", t.id));
    hooks.redraw(t);
    cm.focus();
  } catch (e) { toast("Can't edit " + t.name, e); }
}

// read goes back to the read view. Unsaved text stays, and is what it shows.
export async function read(t) {
  if (!isEditing(t)) return;
  if (t.ed.dirty) await fresh(t);
  if (!isEditing(t)) return;
  if (t.ed.dirty) t.ed.open = false;
  else forget(t);
  hooks.redraw(t);
  $("page").focus();
}

export async function restore(t) {
  try {
    await load();
    const e = await api("Restore", t.id);
    begin(t, e);
    t.ed.saved = null; // nothing it equals is on disk
    t.ed.dirty = true;
    t.unsaved = false;
    hooks.redraw(t);
    cm.focus();
    preview(t);
    toast("Your text is back", e.moved ? "The file changed since you typed it. Saving will show you the difference." : "It isn't saved yet.", !e.moved);
  } catch (e) { toast("Could not bring the text back", e); }
}

// ---------- Typing ----------
function changed(t) {
  const ed = t.ed;
  ed.rev = ++rev;
  if (!ed.dirty || ed.sent) { // the first change, also the first one while a save runs
    ed.sent = false;
    const first = !ed.dirty;
    ed.dirty = true;
    keep(t); // at once, so Najm knows there is something to lose
    if (first) hooks.redraw(t);
  }
  clearTimeout(ed.timer);
  ed.timer = setTimeout(() => settle(t), 600);
  ed.since ??= Date.now();
  if (Date.now() - ed.since > 4000) settle(t); // someone who never pauses
  if (hooks.alone()) ed.stale = true; // nobody sees the preview
  else preview(t);
}

function settle(t) {
  const ed = t.ed;
  if (!ed) return;
  clearTimeout(ed.timer);
  ed.since = null;
  if (ed.dirty && textOf(t) === ed.saved) { // undone back to the file
    ed.dirty = false;
    ed.queue = ed.queue.then(() => api("Discard", t.id)).catch(() => {});
    hooks.redraw(t);
  } else if (ed.dirty) keep(t);
}

let warned = false;
function keep(t) {
  const text = textOf(t), n = t.ed.rev;
  if (t.ed.held) return; // its file is changing form: see carry
  t.ed.queue = t.ed.queue.then(() => api("Draft", t.id, text, n)).catch((e) => {
    if (!warned) toast("Unsaved text isn't protected", "Najm could not keep a copy while you type, so save often. " + message(e));
    warned = true;
  });
}

// handOver gives Go the text as it is now, for a file that is about to lock.
export const handOver = (t) => api("Draft", t.id, textOf(t), t.ed.rev);

// The preview follows typing, and slows down for large files.
let cost = 0, busy = false, again = null;
function preview(t) {
  again = t;
  if (busy) return;
  busy = true;
  setTimeout(async () => {
    const x = again;
    again = null;
    const start = performance.now();
    if (x.ed) await render(x);
    cost = performance.now() - start;
    busy = false;
    if (again) preview(again);
  }, Math.min(1500, 120 + cost * 2));
}

async function render(t) {
  const ed = t.ed, n = ed.rev;
  try {
    const r = await api("Preview", textOf(t));
    if (t.ed !== ed) return;
    ed.html = r;
    if (ed.rev === n) ed.stale = false;
    hooks.preview(t);
  } catch (e) { if (t.ed === ed) toast("No preview", e); }
}

// fresh brings the page up to date with text typed while only the editor showed.
export async function fresh(t) { if (t?.ed?.stale) await render(t); }

// ---------- Saving ----------
// save returns true once the text is on disk. Go asks for whatever it needs
// first; "Cancel" anywhere leaves the text in the editor.
export async function save(t) {
  if (!t?.ed) return true;
  // Ctrl+S again while a save runs: what was typed in between goes too.
  if (t.ed.saving) return t.ed.saving.then((ok) => (ok && isDirty(t) ? save(t) : ok));
  const run = saveNow(t).finally(() => { if (t.ed) t.ed.saving = null; });
  t.ed.saving = run;
  return run;
}

async function saveNow(t) {
  const ed = t.ed;
  const o = {};
  clearTimeout(ed.timer);
  await ed.queue;
  for (;;) {
    const text = textOf(t);
    o.rev = ed.rev;
    ed.sent = true; // from here on, new text is newer than what is being saved
    let r;
    try { r = await api("Save", t.id, text, o); } catch (e) { toast("Not saved: " + t.name, e); return false; } finally { ed.sent = false; }
    if (r.kind === "saved") {
      ed.saved = text;
      ed.dirty = textOf(t) !== text; // typed on while saving
      if (!ed.dirty && ed.rev > o.rev) ed.queue = ed.queue.then(() => api("Discard", t.id)).catch(() => {}); // typed on, and undone
      t.unsaved = false;
      t.disk = false;
      hooks.merge(r.tab);
      if (ed.dirty) keep(t);
      hooks.redraw(t);
      if (r.warning) toast("Saved, with a problem", r.warning);
      else toast("Saved " + t.name, "", true);
      return true;
    }
    if (r.kind === "confirm") {
      const a = await ask({
        title: "Save changes to this file?",
        body: [el("p", "mono", t.path), "It isn't in your workspace. Najm keeps the version before each save in its history for 30 days, and won't ask again for this file until you close Najm."],
        buttons: [{ text: "Cancel" }, { text: "Save", value: true, main: true }],
      });
      if (!a) return false;
      o.confirmed = true;
    } else if (r.kind === "secrets") {
      const a = await askSecrets(r.findings, true);
      if (!a) return false;
      if (a === "lock") return hooks.lock(t);
      if (a === "keep") o.keepSecrets = true;
      else if (!(await redact(t))) return false;
    } else if (r.kind === "conflict") {
      if (!(await askConflict(t, r, o))) return false;
    } else if (r.kind === "gone") {
      const a = await ask({ title: "This file is no longer there", body: [el("p", "mono", t.path), "It was deleted, renamed or moved outside Najm."], buttons: [{ text: "Cancel" }, { text: "Write it again", value: true, main: true }] });
      if (!a) return false;
      o.recreate = true;
    } else { toast("Not saved: " + t.name); return false; }
  }
}

// askConflict shows what changed on disk. True means: replace it, and o says
// which version the user saw.
export async function askConflict(t, r, o) {
  const a = await ask({
    title: "This file changed on disk", wide: true,
    body: [`Someone or something else changed ${t.name} after you opened it. Red is what is in the file now, green is your text.`, diffView(r.diff)],
    buttons: [{ text: "Keep editing" }, { text: "Use the file on disk", value: "disk" }, { text: "Replace with my text", value: "mine", main: true }],
  });
  if (a === "mine") { o.overwrite = r.token; return true; }
  if (a === "disk") {
    try {
      const v = await api("TakeDisk", t.id, textOf(t));
      forget(t);
      t.disk = false;
      hooks.merge(v);
      hooks.redraw(t);
      toast("Showing the file on disk", "Your text is in this file's history.", true);
    } catch (e) { toast("Nothing changed", e); }
  }
  return false;
}

export function askSecrets(found, canLock) {
  const list = el("ul", "found");
  for (const f of found.slice(0, 20)) {
    const li = el("li");
    li.append(el("b", null, `Line ${f.line}: ${f.name}`), el("span", "mono", f.masked));
    list.append(li);
  }
  if (found.length > 20) list.append(el("li", null, `and ${found.length - 20} more`));
  return ask({
    title: found.length === 1 ? "This looks like a password or key" : `${found.length} passwords or keys found`, wide: true,
    body: [
      "Saved as text, anyone who can open the file can read it.", list,
      el("p", "muted", "A placeholder replaces it with <REDACTED>, so keep the real one in your password manager first." + (canLock ? " Or lock the whole file with a password: then it can hold secrets." : "")),
    ],
    buttons: [{ text: "Cancel" }, { text: "Keep it", value: "keep" }, ...(canLock ? [{ text: "Lock this file instead", value: "lock" }] : []), { text: "Use a placeholder", value: "redact", main: true }],
  });
}

async function redact(t) {
  try {
    const clean = await api("Redact", textOf(t));
    if (t === shown) cm.replace(clean);
    else t.ed.state = cm.state(clean);
    if (t.ed.saved != null && (await api("Redact", t.ed.saved)) !== t.ed.saved) toast("Older versions may still hold it", "The file was saved with it before. To remove those copies too, use History > Delete all versions.");
    return true;
  } catch (e) { toast("Not saved", e); return false; }
}

// carry runs a change of a file's form (a password set, changed or removed),
// which starts its editor afresh. Words typed while it runs come along.
export async function carry(t, change) {
  const open = isEditing(t), ed = t.ed;
  if (ed) { clearTimeout(ed.timer); await ed.queue; ed.held = true; }
  const before = ed ? textOf(t) : null;
  let tab, now = before;
  try { tab = await change(before); } finally {
    if (ed) { ed.held = false; now = textOf(t); }
    if (!tab && now !== before) keep(t);
  }
  if (!tab) return false;
  forget(t);
  hooks.merge(tab);
  hooks.redraw(t);
  if (open) {
    await edit(t);
    if (now !== before && t === shown) cm.replace(now);
  }
  return true;
}

export async function discard(t) {
  const a = await ask({ title: "Discard your unsaved text?", body: `What you typed in ${t.name} since the last save will be gone.`, buttons: [{ text: "Cancel" }, { text: "Discard", value: true, main: true, danger: true }] });
  if (!a) return false;
  return drop(t);
}
export async function drop(t) {
  try {
    if (t.ed) { clearTimeout(t.ed.timer); await t.ed.queue; }
    await api("Discard", t.id);
    forget(t);
    t.unsaved = false;
    if (t.disk) { t.disk = false; hooks.merge(await api("Reload", t.id)); }
    hooks.redraw(t);
    return true;
  } catch (e) { toast("Could not discard", e); return false; }
}

// mayClose asks about one tab's unsaved text. True means it can go.
export async function mayClose(t) {
  if (!isDirty(t)) return true;
  const a = await ask({ title: `Save ${t.name} before closing?`, buttons: [{ text: "Cancel" }, { text: "Don't save", value: "no", danger: true }, { text: "Save", value: "yes", main: true }] });
  if (a === "yes") return (await save(t)) && !isDirty(t); // typed on while it was saved: stay
  return a === "no" ? drop(t) : false;
}

let quitting = false;
export async function quit() {
  if (quitting) return;
  quitting = true;
  try {
    await Promise.all([...state.tabs.values()].map((t) => t.ed?.saving)); // a save under way decides first
    const dirty = () => state.order.map((id) => state.tabs.get(id)).filter(isDirty);
    const ts = dirty();
    if (ts.length) {
      const list = el("ul");
      for (const t of ts) list.append(el("li", null, t.name));
      const a = await ask({
        title: ts.length === 1 ? "Save your text before closing?" : `Save ${ts.length} files before closing?`, body: list,
        buttons: [{ text: "Cancel" }, { text: "Don't save", value: "no", danger: true }, { text: ts.length === 1 ? "Save" : "Save all", value: "yes", main: true }],
      });
      let go = Boolean(a);
      for (const t of ts) if (go) go = a === "yes" ? await save(t) : await drop(t);
      if (!go) { api("StayOpen").catch(() => {}); return; }
    }
    if (!dirty().length) await api("Quit");
    else api("StayOpen").catch(() => {}); // words typed while it was saving
  } finally { quitting = false; }
}

// ---------- The file changed on disk ----------
export async function onDisk(ids) {
  for (const id of ids || []) {
    const t = state.tabs.get(id);
    if (!t || t.ed?.saving) continue;
    if (isDirty(t)) {
      if (!t.disk) { t.disk = true; hooks.redraw(t); }
      continue;
    }
    try {
      const v = await api("Reload", id);
      if (isDirty(t)) { t.disk = true; hooks.redraw(t); continue; } // typed meanwhile: saving will compare
      const open = isEditing(t);
      const was = t.encrypted && !t.locked;
      forget(t);
      hooks.merge(v);
      if (was && t.locked) toast(t.name + " needs its password again", "Another program changed it, and it no longer opens with the password you gave.");
      else if (open) begin(t, await api("Edit", id));
      t.gone = false;
      hooks.redraw(t);
    } catch (e) {
      if (!t.gone) { t.gone = true; hooks.redraw(t); }
    }
  }
}

// ---------- History ----------
export async function historyDialog(t) {
  let vs;
  try { vs = await api("History", t.id); } catch (e) { toast("No history", e); return; }
  const d = $("dlg-history");
  const list = $("hist-list"), view = $("hist-view");
  const back = $("hist-restore"), clear = $("hist-clear");
  $("hist-name").textContent = t.name;
  list.replaceChildren();
  view.replaceChildren(el("p", "muted", vs.length ? "Pick a version to compare it with the file." : "Najm keeps a version each time you save this file. There are none yet."));
  back.disabled = true;
  clear.hidden = !vs.length;
  let picked = null;
  vs.forEach((v, i) => {
    const b = button("ver", null, async () => {
      picked = v;
      for (const x of list.children) x.setAttribute("aria-current", String(x === b));
      back.disabled = true;
      try {
        const r = await api("HistoryDiff", t.id, v.id);
        if (picked !== v) return;
        view.replaceChildren(el("p", "muted", r.lines.length ? "Going back to this version removes the red lines and brings back the green ones." : "This version is the same as the file."), diffView(r));
        back.disabled = !r.lines.length || isDirty(t);
        if (isDirty(t)) view.prepend(el("p", "warn", "Save or discard your changes before you go back to a version."));
      } catch (e) { view.replaceChildren(el("p", "warn", message(e))); }
    });
    b.append(el("b", null, when(v.time)), el("small", null, fmtSize(v.size) + (i === 0 ? ", newest" : "")));
    list.append(b);
  });
  back.onclick = async () => {
    if (!picked) return;
    try {
      const r = await api("HistoryRestore", t.id, picked.id);
      if (r.kind !== "saved") throw new Error("the file could not be replaced");
      forget(t);
      hooks.merge(r.tab);
      hooks.redraw(t);
      d.close();
      toast("Went back to the version of " + when(picked.time), "The text it replaced is in history too.", true);
    } catch (e) { toast("Not restored", e); }
  };
  clear.onclick = async () => {
    d.close();
    const a = await ask({ title: "Delete all versions of this file?", body: `The file itself stays. The ${vs.length} stored version(s) can't come back.`, buttons: [{ text: "Cancel" }, { text: "Delete versions", value: true, main: true, danger: true }] });
    if (a) api("HistoryClear", t.id).then(() => toast("Versions deleted", "", true), (e) => toast("Not deleted", e));
  };
  d.onclose = () => { list.replaceChildren(); view.replaceChildren(); }; // nothing of a locked file stays in the page
  d.showModal();
  list.firstElementChild?.click();
}
