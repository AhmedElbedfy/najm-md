// Files with a password: locking, unlocking, locking by itself, changing the
// password, and the activity log. Passwords go to Go and are not kept here.
import { $, activeTab, api, ask, button, closeDialogs, el, message as sentence, state, toast, when } from "./base.js";
import * as ed from "./edit.js";

let hooks = null; // from app.js
let idle = 5;     // minutes, for the texts

export const isOpen = (t) => Boolean(t?.encrypted && !t.locked);
const NO_RECOVERY = "A lost password can't be recovered. Not by Najm, not by its maker, not by anyone. Keep it in your password manager.";

// ---------- Password fields ----------
// passwordField has a Show button and tells what is easy to get wrong.
function passwordField(label, fresh) {
  const box = el("div", "field");
  const l = el("label", null, label);
  const row = el("div", "pw");
  const i = el("input");
  i.type = "password";
  i.id = l.htmlFor = "pw-" + Math.random().toString(36).slice(2);
  i.autocomplete = "off";
  i.spellcheck = false;
  i.dir = "auto";
  const hint = el("small", "muted");
  hint.setAttribute("aria-live", "polite");
  const eye = button("btn ghost", "Show", () => {
    i.type = i.type === "password" ? "text" : "password";
    eye.textContent = i.type === "password" ? "Show" : "Hide";
    i.focus();
  });
  let caps = false;
  const tell = () => {
    const v = i.value, out = [];
    if (caps) out.push("Caps Lock is on.");
    if (/^\s|\s$/.test(v)) out.push("It starts or ends with a space.");
    if (/[\u0600-\u06ff]/.test(v)) out.push("It has Arabic letters: check that the keyboard was on Arabic on purpose.");
    if (fresh && v.length >= 8 && (v.length < 12 || /^\d+$/.test(v) || new Set(v).size < 5)) out.push("Easy to guess for someone who has the file. A sentence of four or more words is much stronger.");
    hint.textContent = out.join(" ");
  };
  i.addEventListener("input", tell);
  i.addEventListener("keyup", (e) => { const on = e.getModifierState?.("CapsLock") || false; if (on !== caps) { caps = on; tell(); } });
  row.append(i, eye);
  box.append(l, row, hint);
  return { box, input: i, tell, wipe() { i.value = ""; i.type = "password"; eye.textContent = "Show"; tell(); } };
}

const problem = () => { const p = el("p", "warn"); p.setAttribute("role", "alert"); p.hidden = true; return [p, (text) => { p.textContent = text; p.hidden = !text; }]; };

// newPassword checks a new password and its repetition.
function newPassword(a, b, say) {
  if ([...a.input.value].length < 8) { say("Use at least 8 characters."); a.input.focus(); return undefined; }
  if (a.input.value !== b.input.value) { say("The two passwords are different. Use Show to compare them."); b.input.focus(); return undefined; }
  return a.input.value;
}

// ---------- Locking a file with a password ----------
// lockFile returns true once the file is locked.
export async function lockFile(t) {
  if (!t || t.locked) return false;
  if (t.encrypted) return lockNow(t).then(() => true);
  if (t.unsaved && !t.ed) { toast("First decide about your unsaved text", "Continue with it or discard it, then lock the file."); return false; }
  const a = passwordField("Password", true), b = passwordField("The same password again");
  const [err, say] = problem();
  const more = el("details", "limits");
  more.append(el("summary", null, "What the lock can't do"));
  const ul = el("ul");
  for (const x of [
    "The readable file is deleted, not wiped. Recovery tools, backups, and the version history of OneDrive or a file server may still have it.",
    "Copies you made yourself (another folder, a mail) stay readable.",
    "While the file is open, its text is in this PC's memory, which Windows may write to disk (page file, sleep, crash reports). BitLocker covers that.",
    "Best for real secrets: make a new file, lock it while it is empty, then type. Its text never touches the disk readable.",
  ]) ul.append(el("li", null, x));
  more.append(ul);
  const name = t.name.replace(/\.(md|markdown)$/i, "") + ".md.enc";
  const names = el("p");
  names.append(bdi(t.name), " becomes ", bdi(name), ". Najm also locks the earlier versions, unsaved text and deleted copies it keeps of it.");
  const pw = await ask({
    title: "Lock this file with a password", wide: true,
    body: [names, a.box, b.box, err, el("p", "alarm", NO_RECOVERY), more],
    buttons: [{ text: "Cancel" }, { text: "Lock", main: true }], read: () => newPassword(a, b, say),
  });
  a.wipe(); b.wipe();
  if (!pw) return false;
  const o = {};
  for (;;) {
    const e = t.ed;
    if (e) { clearTimeout(e.timer); await e.queue; }
    o.edited = ed.isDirty(t);
    o.text = o.edited ? ed.textOf(t) : "";
    let r;
    try { r = await api("LockFile", t.id, pw, o); } catch (x) { toast("Not locked: " + t.name, x); return false; }
    if (r.kind === "locked") {
      const editing = ed.isEditing(t);
      ed.forget(t);
      t.disk = false;
      hooks.merge(r.tab);
      hooks.redraw(t);
      hooks.renamed();
      if (editing) await ed.edit(t);
      if (r.warning) toast("Locked, with a problem", r.warning);
      else toast("Locked: " + t.name, `It stays open for you until ${until()}.`, true);
      return true;
    }
    if (r.kind === "conflict") {
      if (!(await ed.askConflict(t, r, o))) return false;
      continue;
    }
    toast("Not locked", "The file is no longer there. It was deleted, renamed or moved outside Najm.");
    return false;
  }
}

const bdi = (text) => el("bdi", "mono", text);
const until = () => (idle ? (idle === 1 ? "1 minute" : idle + " minutes") + " without use, or until Windows locks" : "Windows locks or sleeps");

// ---------- Locking again ----------
// lockNow closes an open file. Text that isn't saved stays with it, encrypted.
export async function lockNow(t, why) {
  if (!t?.encrypted || (t.locked && !t.held)) return;
  const e = t.ed, dirty = ed.isDirty(t);
  try {
    if (e?.saving) await e.saving;
    if (e) {
      clearTimeout(e.timer);
      await e.queue;
      if (ed.isDirty(t)) await api("Draft", t.id, ed.textOf(t)).catch((x) => toast("Your unsaved text is only in memory", x));
    }
    const v = await api("Relock", t.id);
    ed.forget(t);
    t.resume = dirty;
    t.why = why || "";
    hooks.merge(v);
    hooks.redraw(t);
    hooks.concealed();
  } catch (x) { toast("Could not lock " + t.name, x); }
}

export async function lockAll() {
  const open = [...state.tabs.values()].filter(isOpen);
  await Promise.all(open.map((t) => lockNow(t)));
  if (open.length) toast(open.length === 1 ? "Locked 1 file" : `Locked ${open.length} files`, "", true);
}

// auto runs when Go says that Najm locks by itself.
export async function auto({ ids, why }) {
  closeDialogs(); // they can show text, or hold a half-typed password
  await Promise.all(ids.map((id) => lockNow(state.tabs.get(id), why)));
}

// ---------- Unlocking ----------
let field = null, timer = null, shownFor = null;

export function setup(h) {
  hooks = h;
  field = passwordField("Password");
  $("unlock-field").append(field.box);
  $("unlock").addEventListener("submit", (e) => { e.preventDefault(); unlock(); });
  $("unlock-history").addEventListener("click", () => ed.historyDialog(activeTab()));
  let last = 0;
  let at = "";
  const used = (e) => {
    if (e.type === "pointermove") { // the page can move under a mouse that lies still
      const p = e.screenX + "," + e.screenY;
      if (p === at) return;
      at = p;
    }
    const now = Date.now();
    if (now - last < 5000 || ![...state.tabs.values()].some(isOpen)) return;
    last = now;
    api("Active").catch(() => {});
  };
  for (const ev of ["pointerdown", "pointermove", "keydown", "wheel"]) addEventListener(ev, used, { capture: true, passive: true });
}

// card fills the lock card for the tab on screen, or clears it.
export function card(t) {
  if (!t || !t.locked) { if (shownFor) { field.wipe(); shownFor = null; } return; }
  const fresh = shownFor !== t.id;
  if (fresh) {
    field.wipe();
    $("unlock-remember").checked = false;
    message("");
    clearInterval(timer);
    $("unlock-go").disabled = false;
    $("unlock-go").textContent = "Unlock";
  }
  shownFor = t.id;
  $("lock-name").textContent = t.name;
  const lines = [];
  if (t.held) lines.push("The password is right, but the file is damaged or was changed by something other than Najm, so it can't be opened. Its earlier versions are open now: pick one to put back. The damaged file goes to the trash.");
  else {
    const why = { idle: `Najm locked it after ${idle === 1 ? "1 minute" : idle + " minutes"} without use.`, windows: "Najm locked it when Windows was locked.", sleep: "Najm locked it when this PC went to sleep." }[t.why];
    if (why) lines.push(why);
    if (t.damaged) lines.push("This file looks damaged. With its password you can still get back the earlier versions Najm kept.");
    if (t.unsaved) lines.push("It has text you didn't save. That is encrypted too, and comes back when you unlock.");
  }
  $("lock-lines").replaceChildren(...lines.map((x) => el("p", null, x)));
  $("lock-title").textContent = t.held ? "This file is damaged" : "This file is locked";
  $("unlock").hidden = t.held;
  $("unlock-history").hidden = !t.held;
  // Ready to type, unless the user is typing somewhere else.
  if (fresh) setTimeout(() => { if (activeTab() === t && !document.querySelector("dialog[open]") && document.activeElement !== $("search")) focusCard(); });
}
export const focusCard = () => (activeTab()?.held ? $("unlock-history") : field.input).focus();

const message = (text) => { $("unlock-msg").textContent = text; $("unlock-msg").hidden = !text; };

function countdown(seconds, text) {
  const go = $("unlock-go");
  const end = Date.now() + seconds * 1000;
  clearInterval(timer);
  const tick = () => {
    const left = Math.ceil((end - Date.now()) / 1000);
    go.disabled = left > 0;
    go.textContent = left > 0 ? `Wait ${left} s` : "Unlock";
    if (left <= 0) clearInterval(timer);
  };
  message(text);
  tick();
  timer = setInterval(tick, 250);
}

async function unlock() {
  const t = activeTab();
  const go = $("unlock-go");
  const typed = field.input.value;
  if (!t?.locked || go.disabled) return;
  if (!typed) { message("Type the password."); field.input.focus(); return; }
  go.disabled = true;
  go.textContent = "Unlocking\u2026";
  let r;
  try {
    r = await api("Unlock", t.id, [...new Set([typed, typed.normalize("NFC"), typed.normalize("NFD")])], $("unlock-remember").checked);
  } catch (e) {
    go.disabled = false;
    go.textContent = "Unlock";
    message(sentence(e) || "It could not be unlocked.");
    return;
  }
  if (r.kind === "wrong" || r.kind === "wait") {
    if (state.active === t.id) {
      countdown(r.wait, r.kind === "wrong" ? "This password doesn't open the file. Check the keyboard language and Caps Lock." : "Wait a moment before the next try.");
      field.input.select();
      field.input.focus();
    }
    return;
  }
  field.wipe();
  go.disabled = false;
  go.textContent = "Unlock";
  message("");
  hooks.merge(r.tab);
  hooks.redraw(t);
  hooks.opened();
  if (r.kind === "damaged") { $("unlock-history").focus(); return; }
  if (t.resume && t.unsaved) await ed.restore(t);
  else $("page").focus();
  t.resume = false;
  t.why = "";
}

// ---------- Changing and removing the password ----------
export async function passwordDialog(t) {
  if (!isOpen(t)) return;
  if (ed.isDirty(t) || t.unsaved) { toast("Save or discard your changes first", "Then change or remove the password."); return; }
  const a = await ask({
    title: "Password of " + t.name, body: "Najm asks for the current password again, so nobody can change it on a PC you left open.",
    buttons: [{ text: "Cancel" }, { text: "Remove password\u2026", value: "remove" }, { text: "Change password\u2026", value: "change", main: true }],
  });
  if (a === "change") change(t);
  if (a === "remove") remove(t);
}

async function change(t) {
  const now = passwordField("Current password"), a = passwordField("New password", true), b = passwordField("The new password again");
  const [err, say] = problem();
  const v = await ask({
    title: "Change the password", wide: true,
    body: [now.box, a.box, b.box, err, el("p", null, "Najm's earlier versions and deleted copies of this file get the new password too. Copies elsewhere, such as backups, keep the old one."), el("p", "alarm", NO_RECOVERY)],
    buttons: [{ text: "Cancel" }, { text: "Change password", main: true }],
    read: () => { if (!now.input.value) { say("Type the current password."); now.input.focus(); return undefined; } const n = newPassword(a, b, say); return n && [now.input.value, n]; },
  });
  for (const f of [now, a, b]) f.wipe();
  if (v) apply(t, "The password wasn't changed", "Password changed", () => api("ChangePassword", t.id, v[0], v[1]));
}

async function remove(t) {
  const now = passwordField("Current password");
  const [err, say] = problem();
  const v = await ask({
    title: "Remove the password?", wide: true,
    body: [`${t.name} becomes ${t.name.replace(/\.enc$/i, "")}, which anyone who can open the folder can read. Its earlier versions become readable too. Deleted copies in the trash stay locked.`, now.box, err],
    buttons: [{ text: "Cancel" }, { text: "Remove password", main: true, danger: true }],
    read: () => { if (!now.input.value) { say("Type the current password."); return undefined; } return now.input.value; },
  });
  now.wipe();
  if (v) apply(t, "The password wasn't removed", "Password removed", () => api("RemovePassword", t.id, v));
}

async function apply(t, bad, good, f) {
  try {
    const r = await f();
    ed.forget(t);
    hooks.merge(r.tab);
    hooks.redraw(t);
    hooks.renamed();
    if (r.warning) toast(good + ", with a problem", r.warning);
    else toast(good, "", true);
  } catch (e) { toast(bad, e); }
}

// ---------- Settings ----------
export async function settings() {
  const box = $("idle");
  try {
    const s = await api("Settings");
    idle = s.idleMinutes;
    box.replaceChildren(...s.choices.map((m) => {
      const o = el("option", null, m === 0 ? "Only when Windows locks or sleeps" : m === 60 ? "1 hour without use" : m === 1 ? "1 minute without use" : m + " minutes without use");
      o.value = m;
      o.selected = m === idle;
      return o;
    }));
  } catch (e) { toast("Settings can't be shown", e); }
  box.onchange = async () => {
    try { idle = (await api("SetIdleMinutes", Number(box.value))).idleMinutes; hooks.status(); } catch (e) { toast("Not changed", e); }
  };
}
export const statusText = () => `Locked file, open until ${until()}`;

// ---------- Activity log ----------
const EVENTS = {
  start: ["Najm started", "other"], ready: ["Window ready", "other"], quit: ["Najm closed", "other"], setting: ["Setting changed", "other"],
  open: ["Opened", "files"], close: ["Closed", "files"], save: ["Saved", "files"], new_file: ["New file", "files"], new_folder: ["New folder", "files"],
  rename: ["Renamed", "files"], move: ["Moved", "files"], delete: ["Deleted (to the trash)", "files"], trash_restored: ["Restored from the trash", "files"],
  trash_deleted: ["Deleted for good", "files"], history_restored: ["Went back to an earlier version", "files"], history_cleared: ["Earlier versions deleted", "files"],
  save_to_workspace: ["Copied to the workspace", "files"], unsaved_restored: ["Unsaved text brought back", "files"], workspace: ["Workspace opened", "files"],
  secrets_kept: ["Saved with a suspected secret", "files"],
  lock_file: ["Locked with a password", "locks"], lock: ["Locked again", "locks"], unlock: ["Unlocked", "locks"], unlock_failed: ["Unlock failed", "locks"],
  unlock_damaged: ["Unlocked a damaged file's versions", "locks"], password_changed: ["Password changed", "locks"], password_removed: ["Password removed", "locks"],
  change_undone: ["Interrupted change undone", "locks"], change_finished: ["Interrupted change finished", "locks"],
  image_blocked: ["Picture refused", "refused"], link_blocked: ["Link refused", "refused"], link_external: ["Web link opened in the browser", "files"],
};
const WHY = { idle: "no use for a while", windows: "Windows was locked", sleep: "the PC went to sleep" };
const FROM = { argument: "from Windows", "second-launch": "from Windows", drop: "dropped on Najm", dialog: "with the Open button", link: "from a link", recent: "from recent files", workspace: "from the workspace", trash: "from the trash", "unsaved-text": "it had unsaved text", new: "new file" };
function detailOf(e) {
  if (e.event === "lock") return WHY[e.detail] || e.detail || "";
  if (e.event === "open") return FROM[e.detail] || e.detail || "";
  if (e.event === "history_restored") return ""; // the version's ID
  return e.detail || "";
}
let entries = [];

export async function logDialog() {
  try { entries = await api("ActivityLog"); } catch (e) { toast("The log can't be shown", e); return; }
  $("log-find").value = "";
  $("log-kind").value = "all";
  drawLog();
  $("dlg-log").showModal();
}

export function drawLog() {
  const kind = $("log-kind").value, q = $("log-find").value.trim().toLowerCase();
  const body = $("log-rows");
  const rows = [];
  for (const e of entries) {
    const [text, k] = EVENTS[e.event] || [e.event.replace(/_/g, " ").replace(/^./, (c) => c.toUpperCase()), /failed|damaged/.test(e.event) ? "refused" : "other"];
    if (kind !== "all" && k !== kind) continue;
    const detail = detailOf(e);
    if (q && !`${text} ${e.path || ""} ${detail}`.toLowerCase().includes(q)) continue;
    const r = el("tr", k === "refused" || e.event === "unlock_failed" ? "bad" : k);
    r.append(el("td", "nowrap", when(e.time)), el("td", "what", text));
    const file = el("td");
    if (e.path) { const n = el("bdi", null, e.path.split(/[\\/]/).pop()); n.title = e.path; file.append(n); }
    r.append(file, el("td", "muted", detail));
    rows.push(r);
    if (rows.length >= 1000) break;
  }
  body.replaceChildren(...rows);
  $("log-none").hidden = rows.length > 0;
}
