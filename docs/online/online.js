// Najm online: the app's window on a web page. Najm's editor on one side and
// the finished page on the other.
// The text stays in this page. It is never put in an address, kept, logged or
// sent: the page's policy allows no connection that could carry it, except to
// the visitor counter, which this file never calls. It leaves only through
// Save, Download and Copy, to a place the person picks.
import { draw } from "./diagrams.js";
import { stars } from "./stars.js";
import { lines, page, paint } from "./direction.js";

const ar = document.documentElement.lang === "ar";
const say = ar ? {
  editor: "نص Markdown", wait: "لحظة، تُحمَّل أداة نجم…", failed: "لم تُحمَّل أداة نجم. نصّك ما زال هنا: انسخه، ثم أعد تحميل الصفحة.",
  slow: "هذا النص ثقيل جدًا على هذه الصفحة. اختصره لتظهر النتيجة.", large: "النص أطول من ميجابايت واحد، وهو حد هذه الصفحة.",
  copy: "انسخ", copied: "نُسخ", copiedText: "نُسخ النص.", copiedPage: "نُسخت الصفحة. الصقها في Word أو في رسالة بريد.", noCopy: "المتصفح لم يسمح بالنسخ.",
  cleared: "مُسح النص.", opened: (n) => `فُتح ${n}.`, saved: (n) => `حُفظ ${n}.`, down: (n) => `بدأ تنزيل ${n}.`, cantSave: "هذا المتصفح لا يحفظ في الملف نفسه، فبدأ تنزيل نسخة.",
  moved: "تغيّر الملف خارج هذه الصفحة، فاختر أين تحفظ نصّك.", noSave: "لم يُحفظ الملف. جرّب «نزّل».", noOpen: "لم يُفتح الملف.", notText: "هذا الملف ليس نصًّا بترميز UTF-8، فلا يمكن فتحه هنا.", big: "الملف أكبر من ميجابايت واحد، وهو حد هذه الصفحة.",
  esc: "اضغط Esc للرجوع.", back: "رجوع", keep: "لتجد نجم مرة أخرى، اضغط Ctrl+D لتضيف هذه الصفحة إلى المفضلة.", unsaved: "غير محفوظ",
  words: (n, of) => `الكلمات: ${of == null ? n : `${n} من ${of}`}`, letters: (n, of) => `الحروف: ${of == null ? n : `${n} من ${of}`}`,
  done: "تمت", todo: "لم تتم", picture: "الرسم", text: "النص", image: "صورة", open: "افتحها في تبويب جديد", noImage: "لا تُعرض الصور في هذه الصفحة.", noLink: "روابط الملفات الأخرى تعمل في برنامج نجم فقط.",
  dirs: { auto: "اتجاه النص تلقائي: كل سطر بحسب أول حرف فيه.", rtl: "النص يبدأ من اليمين. الكود يبقى من اليسار.", ltr: "النص يبدأ من اليسار." },
  diagram: "رسم. زر «النص» يعرض نصّه.", cantDraw: "لا يمكن رسم هذا، فظهر نصّه.", line: "السطر", most: "تُرسم أول 100 رسمة فقط، وهذه تظهر نصًّا.", noMermaid: "لم تُحمَّل أداة الرسم. تحقق من الاتصال ثم عدّل النص.",
} : {
  editor: "Markdown text", wait: "One moment, Najm is loading…", failed: "Najm couldn’t load. Your text is still here: copy it, then reload the page.",
  slow: "This text is too heavy for this page. Shorten it to see the result.", large: "The text is longer than 1 MB, the limit of this page.",
  copy: "Copy", copied: "Copied", copiedText: "The text is copied.", copiedPage: "The page is copied. Paste it into Word or an email.", noCopy: "The browser didn’t allow copying.",
  cleared: "The text is cleared.", opened: (n) => `Opened ${n}.`, saved: (n) => `Saved ${n}.`, down: (n) => `Downloading ${n}.`, cantSave: "This browser can’t save to the same file, so a copy is downloading.",
  moved: "The file was changed outside this page, so pick where to save your text.", noSave: "The file wasn’t saved. Try Download.", noOpen: "The file couldn’t be opened.", notText: "This file isn’t UTF-8 text, so it can’t be opened here.", big: "The file is larger than 1 MB, the limit of this page.",
  esc: "Press Esc to go back.", back: "Go back", keep: `To find Najm again, press ${/Mac/.test(navigator.platform) ? "Cmd" : "Ctrl"}+D to add this page to your favorites.`, unsaved: "Not saved",
  words: (n, of) => (of == null ? `${n} ${n === 1 ? "word" : "words"}` : `${n} of ${of} words`), letters: (n, of) => (of == null ? `${n} ${n === 1 ? "letter" : "letters"}` : `${n} of ${of} letters`),
  done: "Done", todo: "Not done", picture: "Diagram", text: "Text", image: "Picture", open: "Open in a new tab", noImage: "This page doesn’t show pictures.", noLink: "Links to other files work only in the Najm app.",
  dirs: { auto: "The direction is automatic: each line goes by its first letter.", rtl: "The text starts from the right. Code stays left to right.", ltr: "The text starts from the left." },
  diagram: "Diagram. The Text button shows its text.", cantDraw: "This diagram can’t be drawn, so its text is shown.", line: "Line", most: "The first 100 diagrams are drawn. This one is shown as text.", noMermaid: "The drawing tool couldn’t load. Check the connection, then change the text.",
};
const $ = (id) => document.getElementById(id);
const root = document.documentElement, win = $("try"), area = $("text"), out = $("out"), msg = $("msg");
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const button = (cls, text) => { const b = el("button", cls, text); b.type = "button"; return b; };
const tell = (text) => { if (msg.textContent !== text) msg.textContent = text; };
// The only things kept, in this browser: the theme, the text's direction, the guide open or closed, and that the Ctrl+D line was shown.
const kept = (key) => { try { return localStorage.getItem("najm-online-" + key); } catch { return null; } };
const keep = (key, value) => { try { localStorage.setItem("najm-online-" + key, value); } catch { /* storage is off */ } };

// A short message above the status bar, with an Undo where there is one.
const noteBox = $("note"), noteText = noteBox.querySelector("span"), act = $("act");
let noteTimer = 0, undoing = null;
function note(text, undo, name) {
  clearTimeout(noteTimer);
  undoing = undo || null;
  noteText.textContent = text;
  act.hidden = !undo;
  act.textContent = name || act.dataset.name;
  noteBox.classList.toggle("on", Boolean(text));
  if (text && (!undo || name)) noteTimer = setTimeout(note, 8000, "");
}
act.dataset.name = act.textContent;
act.addEventListener("click", () => { const f = undoing; note(""); f?.(); });
$("hide").addEventListener("click", () => { note(""); ed?.focus(); });

// ---------- The example ----------
// Its result and its diagram are already in the page, so nothing has to load to show them.
const example = area.value = area.defaultValue;
const pic = out.querySelector(".diagram img");
const known = pic && {
  text: /```mermaid\n([^]*?)```/.exec(example)?.[1], alt: pic.alt, width: pic.width, height: pic.height,
  light: pic.src, dark: new URL(pic.previousElementSibling.srcset, document.baseURI).href,
};
let shown = null; // the last clean HTML, or null while the example's own is there

// ---------- The editor ----------
let ed = null, opening = null, typed = false, placed = false;
let way = /^(rtl|ltr)$/.exec(kept("dir"))?.[0] || "auto"; // the direction of the text
const text = () => (ed ? ed.text() : area.value);
const content = () => ed && win.querySelector(".ed").shadowRoot.querySelector(".cm-content");
// The editor's own object, for the few steps its short list has no name for.
// It is how CodeMirror itself finds it (EditorView.findFromDOM).
const view = () => content()?.cmTile?.root?.view || null;
function open() {
  return opening ||= (async () => {
    let lib;
    try { lib = await import("./editor.js"); } catch { return; } // the plain box goes on working
    if (typed && document.activeElement === area) await new Promise((f) => area.addEventListener("blur", f, { once: true }));
    const here = document.activeElement === area, line = area.value.slice(0, area.selectionStart).split("\n").length;
    const box = el("div", "ed");
    area.before(box);
    box.dir = way === "auto" ? root.dir : way;
    const e = lib.create(box, { onChange: changed, onScroll: follow, onSelect: count });
    ed = e;
    paint(box.shadowRoot);
    load(e.state(area.value));
    area.hidden = true;
    box.addEventListener("focusin", () => { placed = true; });
    if (here) { ed.line(line); ed.focus(); }
  })();
}
function load(state) {
  ed.show(state);
  lines(view(), way); // a new state starts with the editor's own directions
  content().setAttribute("aria-label", say.editor);
  content().tabIndex = 0; // so checkers and old readers see that the scrolling part can be reached
}
function follow() {
  const room = out.scrollHeight - out.clientHeight;
  if (room > 0 && ed) out.scrollTop = ed.ratio() * room;
}
area.addEventListener("input", () => { typed = true; changed(); });

// ---------- The file ----------
// text is what the file holds, as far as this page knows. given is what the page put there itself.
const MAX = 1 << 20;
const fresh = () => ({ name: $("file").dataset.name, handle: null, time: 0, crlf: false, bom: false, text: "" });
$("file").dataset.name = $("file").textContent;
let file = { ...fresh(), text: example }, given = example, cleared = null;
const loose = () => { const t = text(); return t.trim() !== "" && t !== file.text && t !== given; };
function mark() {
  const on = loose(), f = $("file");
  f.textContent = file.name + (on ? " •" : "");
  f.title = on ? `${file.name} (${say.unsaved})` : file.name;
  $("save").classList.toggle("main", on);
}
const TYPES = [{ description: "Markdown", accept: { "text/markdown": [".md", ".markdown"], "text/plain": [".txt"] } }];
const gone = (e) => e?.name === "AbortError"; // the person closed the box

async function openFile() {
  if (globalThis.showOpenFilePicker) {
    try {
      const [h] = await showOpenFilePicker({ types: TYPES });
      await take(await h.getFile(), h);
      return;
    } catch (e) { if (gone(e)) return; if (e?.name !== "SecurityError") { note(say.noOpen); return; } }
  }
  $("pick").value = "";
  $("pick").click();
}
$("pick").addEventListener("change", (e) => { const f = e.target.files[0]; if (f) take(f, null).catch(() => note(say.noOpen)); });
async function take(f, handle) {
  if (f.size > MAX) { note(say.big); return; }
  const bytes = await f.arrayBuffer();
  let t;
  try { t = new TextDecoder("utf-8", { fatal: true, ignoreBOM: true }).decode(bytes); } catch { t = "\0"; }
  if (t.includes("\0")) { note(say.notText); return; } // a changed copy of it would be damaged on Save
  await open();
  const was = loose() ? { file, state: ed?.current(), text: text() } : null;
  const bom = t.startsWith("\ufeff"), crlf = t.includes("\r\n");
  t = (bom ? t.slice(1) : t).replace(/\r\n?/g, "\n");
  file = { name: f.name, handle, time: f.lastModified, crlf, bom, text: t };
  cleared = null;
  fill(t);
  note(say.opened(f.name), was && (() => { file = was.file; fill(was.text, was.state); }));
}
// fill puts another text in, with undo steps of its own, so Ctrl+Z never brings one file's text into another.
function fill(t, state) {
  if (ed) load(state || ed.state(t)); else area.value = t;
  placed = false;
  mark();
  changed(false);
}
const packed = () => { const t = text(); return (file.bom ? "\ufeff" : "") + (file.crlf ? t.replace(/\n/g, "\r\n") : t); };
let saving = false;
async function save() {
  if (saving) return;
  if (!globalThis.showSaveFilePicker) { download(say.cantSave); return; }
  saving = true;
  const t = text(), bytes = packed();
  try {
    let h = file.handle;
    if (h) {
      const now = await h.getFile().catch(() => null);
      if (now?.lastModified !== file.time) { h = null; if (now) note(say.moved); }
    }
    h ||= await showSaveFilePicker({ suggestedName: file.name, types: TYPES });
    const w = await h.createWritable();
    await w.write(bytes);
    await w.close();
    file = { ...file, name: h.name, handle: h, time: (await h.getFile()).lastModified, text: t };
    mark();
    note(say.saved(h.name));
  } catch (e) {
    if (e?.name === "SecurityError") download(say.cantSave); else if (!gone(e)) note(say.noSave);
  } finally { saving = false; }
}
function download(words) {
  const a = el("a"), url = URL.createObjectURL(new Blob([packed()], { type: "text/markdown;charset=utf-8" }));
  a.href = url;
  a.download = file.name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 20000);
  file = { ...file, text: text() };
  mark();
  note(words || say.down(file.name));
}
function clear() {
  if (!text()) return;
  cleared = { text: text(), file };
  file = fresh();
  const v = view();
  if (v) v.dispatch({ changes: { from: 0, to: v.state.doc.length }, userEvent: "input.clear" }); // an undo step of its own
  else if (ed) ed.replace(""); else { area.value = ""; changed(); }
  note(say.cleared, () => { if (ed) step("historyUndo"); else { area.value = cleared.text; changed(); } });
  ed?.focus();
}

// ---------- Text to page ----------
let worker = null, ready = false, busy = 0, again = false, timer = 0, guard = 0, turn = 0, own = false;
function boot() {
  if (worker) return;
  ready = false;
  worker = new Worker(new URL("worker.js", import.meta.url));
  worker.onmessage = ({ data }) => {
    if (data.failed) { lost(); return; }
    if (data.ready) { ready = true; if (busy) watch(); return; }
    if (data.id !== busy) return;
    clearTimeout(guard);
    busy = 0;
    if (data.error === "heavy") { const more = again; stop(); tell(say.slow); if (more) ask(); return; } // a new worker takes over
    if (data.html != null) { tell(""); shown = data.html; show(); seen(own); } else tell(say.large);
    if (again) { again = false; ask(); }
  };
  worker.onerror = (e) => { e.preventDefault(); lost(); };
}
function stop() { clearTimeout(guard); worker?.terminate(); worker = null; busy = 0; again = false; }
function lost() { stop(); tell(say.failed); }
function watch() { clearTimeout(guard); guard = setTimeout(() => { stop(); tell(say.slow); }, 10000); }
function changed(mine = true) {
  own = mine;
  if (cleared) {
    if (text() === cleared.text) { file = cleared.file; cleared = null; own = false; note(""); } // Undo or Ctrl+Z after Clear
    else if (text() && undoing) note("");
  }
  clearTimeout(timer);
  timer = setTimeout(ask, 120);
  if (own) pauseHint();
}
function ask() {
  mark();
  count();
  if (busy) { again = true; return; }
  boot();
  busy = ++turn;
  if (ready) watch(); else tell(say.wait);
  worker.postMessage({ id: busy, text: text() });
}

// ---------- The page ----------
function show() {
  // DOMParser builds an inert document: nothing in it loads or runs.
  const body = new DOMParser().parseFromString("<body>" + shown + "</body>", "text/html").body;
  for (const img of body.querySelectorAll("img")) {
    // Only a picture written inside the text itself. Any other address would tell a server what was typed.
    if (/^data:image\/(png|jpeg|gif|webp);base64,/.test(img.getAttribute("src") || "")) continue;
    const box = el("span", "no-pic", say.image + (img.alt ? ": " + img.alt : ""));
    box.title = say.noImage;
    img.replaceWith(box);
  }
  for (const span of body.querySelectorAll(".mj-remote-image")) {
    const url = span.getAttribute("data-remote-src"), alt = span.textContent.replace(/^Remote image: /, "");
    const box = el("span", "no-pic", say.image + ": " + (alt === "image" ? "" : alt + " "));
    box.title = say.noImage;
    if (/^https?:\/\//i.test(url || "")) { const a = el("a", null, say.open); a.href = url; box.append(a); }
    span.replaceWith(box);
  }
  for (const a of body.querySelectorAll("a[href]")) {
    const to = a.getAttribute("href");
    if (/^(https?:\/\/|mailto:)/i.test(to)) { a.target = "_blank"; a.rel = "noopener noreferrer nofollow"; continue; }
    // No typed words in this page's address, so a jump is a click and never a link.
    a.removeAttribute("href");
    if (/^#./.test(to)) { a.dataset.to = to.slice(1); a.tabIndex = 0; a.setAttribute("role", "link"); } else a.title = say.noLink;
  }
  for (const pre of body.querySelectorAll("pre")) {
    const kind = /language-([\w+-]+)/.exec(pre.querySelector("code")?.className || "");
    if (kind) { pre.classList.add("has-lang"); pre.prepend(el("span", "lang", kind[1])); }
    pre.append(button("copy", say.copy));
    pre.tabIndex = 0;
  }
  for (const box of body.querySelectorAll("input")) box.setAttribute("aria-label", box.hasAttribute("checked") ? say.done : say.todo);
  // Lists and tables have no direction of their own: they go by their first letter.
  for (const e of body.querySelectorAll("ul, ol, table, blockquote")) {
    const letter = way === "auto" && /\p{L}/u.exec(e.textContent);
    if (letter) e.dir = /[\u0590-\u08ff\ufb1d-\ufdff\ufe70-\ufefc]/.test(letter[0]) ? "rtl" : "ltr";
  }
  page(body, way);
  const top = out.scrollTop;
  out.replaceChildren(...[...body.childNodes].map((n) => document.adoptNode(n)));
  draw(out, say, plain() ? known : null, () => seen(own, "diagram"));
  out.scrollTop = top;
}
const plain = () => !root.dataset.mjTheme || root.dataset.mjTheme === "plain";
const seen = stars($("stars"), out, ar, note);
// Diagrams are pictures, so new colors mean new pictures.
function recolor() {
  own = false;
  if (shown !== null) { if (out.querySelector(".diagram")) show(); } else if (!plain()) ask();
}
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", recolor);
new MutationObserver(recolor).observe(root, { attributeFilter: ["data-tone", "data-mj-theme"] });

async function copy(b, value, name) {
  try { await navigator.clipboard.writeText(value); b.textContent = say.copied; } catch { note(say.noCopy); return; }
  setTimeout(() => { b.textContent = name; }, 1500);
}
function jump(e) {
  const a = e.target.closest("a[data-to]");
  if (!a) return false;
  let want = a.dataset.to;
  try { want = decodeURIComponent(want); } catch { /* it is not an encoded name */ }
  const all = [...out.querySelectorAll("[id]")];
  const to = all.find((x) => x.id === want) || all.find((x) => x.id === "h-" + want);
  if (to) out.scrollTop += to.getBoundingClientRect().top - out.getBoundingClientRect().top - 12;
  return true;
}
out.addEventListener("click", (e) => {
  const b = e.target.closest(".copy:not(.flip)");
  if (b) copy(b, b.parentElement.querySelector("code")?.textContent || "", say.copy); else jump(e);
});
out.addEventListener("keydown", (e) => { if (e.key === "Enter") jump(e); });

// ---------- Formatting ----------
const step = (type) => content().dispatchEvent(new InputEvent("beforeinput", { inputType: type, bubbles: true, cancelable: true }));
for (const [id, type] of [["undo", "historyUndo"], ["redo", "historyRedo"]]) $(id).addEventListener("click", async () => {
  await open();
  if (ed) { step(type); ed.focus(); } else { area.focus(); document.execCommand(id); }
});
// Before the first click in the text, new things go at its end and not at its first letter.
function place() {
  const v = view();
  if (v && !placed) v.dispatch({ selection: { anchor: v.state.doc.length }, scrollIntoView: true });
  placed = true;
  return v;
}
const signs = Object.fromEntries([...win.querySelectorAll("#guide [data-do]")].map((b) => [b.dataset.do, b]));
async function format(name) {
  await open();
  const v = place(), picked = v && !v.state.selection.main.empty;
  if (!v || name === "diagram" || (!picked && (name === "table" || name === "link"))) sample(signs[name]);
  else if (name === "checklist") tasks(v);
  else if (name === "heading") { const n = ed.active().heading; ed.format(n === 0 ? "h1" : n === 1 ? "h2" : n === 2 ? "h3" : "text"); }
  else if (name === "code") { const r = v.state.selection.main; ed.format(ed.active().block || v.state.sliceDoc(r.from, r.to).includes("\n") ? "block" : "code"); }
  else ed.format(name);
}
// tasks turns the picked lines into checkboxes, or takes the boxes off when all of them have one.
function tasks(v) {
  const { state } = v, r = state.selection.main, list = [];
  for (let n = state.doc.lineAt(r.from).number; n <= state.doc.lineAt(r.to).number; n++) list.push(state.doc.line(n));
  const lines = list.length > 1 ? list.filter((l) => l.text.trim()) : list;
  const now = lines.map((l) => /^([ \t]*)(?:(?:[-*+]|\d{1,9}[.)])[ \t]+)?(\[[ xX]\][ \t]+)?/.exec(l.text));
  const off = now.every((m) => m[2]);
  const changes = state.changes(lines.flatMap((l, i) => {
    const m = now[i], end = l.from + m[0].length;
    if (off) return [{ from: end - m[2].length, to: end }];
    if (m[2]) return [];
    return [m[0].length > m[1].length ? { from: end, insert: "[ ] " } : { from: end, insert: "- [ ] " }];
  }));
  v.dispatch({ changes, selection: state.selection.map(changes, 1), scrollIntoView: true, userEvent: "input" });
  v.focus();
}
// sample adds a line of the quick guide to the text: at the cursor, or below what the cursor is in.
function sample(b) {
  const add = b.dataset.add || b.querySelector("code").textContent, pick = b.dataset.pick || "", v = place();
  if (!v) { area.value = (area.value.trimEnd() ? area.value.trimEnd() + "\n\n" : "") + add + "\n"; changed(); return; }
  const { doc, selection } = v.state, r = selection.main;
  let from = r.from, to = r.to, lead = "", tail = "";
  if (b.hasAttribute("data-in")) { if (/\S/.test(doc.sliceString(Math.max(0, from - 1), from))) lead = " "; }
  else {
    let l = doc.lineAt(r.to);
    const fence = /^\s*(```|~~~)/;
    let inside = false;
    for (let n = 1; n <= l.number; n++) if (fence.test(doc.line(n).text)) inside = !inside;
    const blank = !l.text.trim() && !inside;
    while (!blank && l.number < doc.lines && (inside || doc.line(l.number + 1).text.trim())) { l = doc.line(l.number + 1); if (fence.test(l.text)) inside = !inside; }
    from = blank ? l.from : l.to;
    to = l.to;
    if (!blank) lead = "\n\n"; else if (l.number > 1 && doc.line(l.number - 1).text.trim()) lead = "\n";
    if (l.number < doc.lines && doc.line(l.number + 1).text.trim()) tail = "\n";
  }
  const at = from + lead.length + (pick ? add.indexOf(pick) : add.length);
  v.dispatch({ changes: { from, to, insert: lead + add + tail }, selection: { anchor: at, head: at + pick.length }, scrollIntoView: true, userEvent: "input" });
  v.focus();
}
for (const b of win.querySelectorAll(".fmt [data-do]")) b.addEventListener("click", () => format(b.dataset.do));
for (const b of win.querySelectorAll("#guide li button")) b.addEventListener("click", async () => {
  await open();
  if (phone.matches) { guide(false); side("write"); }
  const picked = view()?.state.selection.main;
  if (picked && !picked.empty && b.dataset.do) await format(b.dataset.do); else sample(b);
});

// ---------- Words, letters and pressed buttons ----------
const wordsIn = (t) => t.split(/\s+/).filter((w) => /[\p{L}\p{N}]/u.test(w)).length;
const lettersIn = (t) => t.replace(/[^\p{L}\p{N}]+/gu, "").length;
let counting = 0, last = null, lastLetters = 0;
function count() {
  if (!counting) counting = requestAnimationFrame(() => {
    counting = 0;
    const doc = ed ? ed.current().doc : area.value;
    if (doc !== last) { last = doc; lastLetters = lettersIn(text()); }
    const info = ed ? ed.info() : { words: wordsIn(area.value), picked: 0, chars: 0 };
    const some = info.chars > 0, state = some && ed.current();
    $("words").textContent = some ? say.words(info.picked, info.words) : say.words(info.words);
    $("letters").textContent = some ? say.letters(lettersIn(state.selection.ranges.map((r) => state.sliceDoc(r.from, r.to)).join("\n")), lastLetters) : say.letters(lastLetters);
    if (!ed) return;
    const on = ed.active();
    for (const b of win.querySelectorAll(".fmt [data-do]")) if (b.dataset.do in on) b.setAttribute("aria-pressed", String(Boolean(on[b.dataset.do])));
  });
}

// ---------- File row ----------
$("open").addEventListener("click", openFile);
$("save").addEventListener("click", save);
$("down").addEventListener("click", () => download());
$("clear").addEventListener("click", async () => { await open(); clear(); });
$("copy").addEventListener("click", async () => {
  menu(null);
  try { await navigator.clipboard.writeText(text()); note(say.copiedText); } catch { note(say.noCopy); }
});
// The finished page for Word or an email: plain HTML with its own borders, and diagrams as PNG pictures.
$("copypage").addEventListener("click", async () => {
  menu(null);
  try {
    const html = pageHTML(), plainText = out.innerText || out.textContent;
    await navigator.clipboard.write([new ClipboardItem({
      "text/html": html.then((h) => new Blob([h], { type: "text/html" })),
      "text/plain": new Blob([plainText], { type: "text/plain" }),
    })]);
    note(say.copiedPage);
  } catch { note(say.noCopy); }
});
async function pageHTML() {
  const doc = document.implementation.createHTMLDocument(""), body = doc.importNode(out, true);
  const live = [...out.querySelectorAll(".diagram img")];
  for (const [i, img] of [...body.querySelectorAll(".diagram img")].entries()) {
    const p = el("p"), pic = doc.createElement("img");
    pic.src = await png(live[i]);
    pic.width = live[i].width;
    pic.height = live[i].height;
    p.append(pic);
    img.closest(".diagram").replaceWith(p);
  }
  for (const e of body.querySelectorAll("button, .lang, .mermaid-note")) e.remove();
  for (const e of body.querySelectorAll("input")) e.replaceWith(e.hasAttribute("checked") ? "☑ " : "☐ ");
  for (const e of body.querySelectorAll("table")) { e.border = "1"; e.cellPadding = "6"; e.style.borderCollapse = "collapse"; }
  for (const e of body.querySelectorAll("pre, code")) e.style.fontFamily = "Consolas, monospace";
  for (const e of body.querySelectorAll("*")) for (const a of [...e.attributes]) if (/^(class|id|tabindex|role|data-|aria-|title$)/.test(a.name)) e.removeAttribute(a.name);
  return body.innerHTML;
}
async function png(img) {
  const pic = new Image();
  await new Promise((ok, no) => { pic.onload = ok; pic.onerror = no; pic.src = img.currentSrc || img.src; });
  const c = document.createElement("canvas"), by = Math.min(2, 4000 / Math.max(img.width, img.height, 1));
  c.width = Math.max(1, img.width * by);
  c.height = Math.max(1, img.height * by);
  const g = c.getContext("2d");
  g.fillStyle = getComputedStyle(root).getPropertyValue("--mj-bg");
  g.fillRect(0, 0, c.width, c.height);
  g.drawImage(pic, 0, 0, c.width, c.height);
  return c.toDataURL("image/png");
}

// ---------- Menus, themes, guide, tabs ----------
const phone = matchMedia("(max-width: 760px)");
function menu(name) {
  for (const b of win.querySelectorAll("[data-menu]")) {
    const on = b.dataset.menu === name;
    b.setAttribute("aria-expanded", String(on));
    $(b.dataset.menu).hidden = !on;
  }
}
for (const b of win.querySelectorAll("[data-menu]")) b.addEventListener("click", () => menu($(b.dataset.menu).hidden ? b.dataset.menu : null));
addEventListener("pointerdown", (e) => { if (!e.target.closest?.(".pop")) menu(null); });
const looks = win.querySelectorAll("[data-look]");
const showLook = () => looks.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.look === (root.dataset.mjTheme || "plain"))));
looks.forEach((b) => b.addEventListener("click", () => { root.dataset.mjTheme = b.dataset.look; keep("look", b.dataset.look); showLook(); }));
showLook();

function guide(on) {
  root.classList.toggle("guide-on", on);
  $("help").setAttribute("aria-expanded", String(on));
  if (!phone.matches) keep("guide", on ? "open" : "closed"); // on a phone it covers the text, so it always starts closed
  ed?.measure();
}
const guideOpen = () => root.classList.contains("guide-on");
$("help").setAttribute("aria-expanded", String(guideOpen()));
$("help").addEventListener("click", () => guide(!guideOpen()));
$("shut").addEventListener("click", () => { guide(false); $("help").focus(); });

function side(name) {
  win.dataset.view = name;
  for (const b of win.querySelectorAll(".views [data-view]")) b.setAttribute("aria-pressed", String(b.dataset.view === name));
  ed?.measure();
}
for (const b of win.querySelectorAll(".views [data-view]")) b.addEventListener("click", () => { if (phone.matches) guide(false); side(b.dataset.view); });

// ---------- Direction of the text ----------
// Automatic goes line by line. The other two turn everything except code. The
// choice is for this page only: Markdown has no place for it in the file.
const ways = win.querySelectorAll("[data-dir]");
function turnText(to, told) {
  way = to;
  ways.forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.dir === to)));
  area.dir = to;
  out.dir = to === "auto" ? "" : to;
  if (ed) { win.querySelector(".ed").dir = to === "auto" ? root.dir : to; lines(view(), to); ed.measure(); }
  own = false;
  if (shown !== null) show(); else if (to !== "auto") page(out, to); else ask();
  if (told) note(say.dirs[to]);
}
ways.forEach((b) => b.addEventListener("click", () => { keep("dir", b.dataset.dir); turnText(b.dataset.dir, true); }));
if (way !== "auto") turnText(way);

// ---------- Fill window and full screen ----------
const wide = () => root.classList.contains("fill");
function fillWindow(on) {
  root.classList.toggle("fill", on);
  $("fill").setAttribute("aria-pressed", String(on));
  for (const e of document.querySelectorAll(".site-header, .lede, #rest, .end, .skip")) e.inert = on; // hidden behind, so the Tab key skips them
  ed?.measure();
  if (on) note(say.esc, () => fillWindow(false), say.back); else note("");
}
$("fill").addEventListener("click", () => fillWindow(!wide()));
$("full").addEventListener("click", () => {
  if (document.fullscreenElement) document.exitFullscreen(); else win.requestFullscreen().catch(() => { $("full").hidden = true; fillWindow(true); });
});
document.addEventListener("fullscreenchange", () => { $("full").setAttribute("aria-pressed", String(Boolean(document.fullscreenElement))); ed?.measure(); });

addEventListener("keydown", (e) => {
  const key = e.key.toLowerCase();
  if (key === "f1") { e.preventDefault(); if (!e.repeat) guide(!guideOpen()); }
  else if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && (key === "s" || (e.code === "KeyS" && key > "~"))) { e.preventDefault(); if (!e.repeat) save(); }
  else if (key === "escape" && !e.defaultPrevented) {
    const b = win.querySelector("[data-menu][aria-expanded=true]");
    if (b) { menu(null); b.focus(); } else if (wide() && !document.fullscreenElement) fillWindow(false);
  }
});

// ---------- An example by its name ----------
// The guide opens one here: online/#try-flowchart. The address holds only that
// name, and only names in examples.js do anything.
async function named() {
  const name = /^#try-([a-z0-9-]{1,40})$/.exec(location.hash)?.[1];
  if (!name) return;
  let list;
  try { list = (await import("./examples.js")).default; } catch { return; }
  if (!Object.hasOwn(list, name)) return;
  const one = ((ar && list[name].ar) || list[name].en).trimEnd() + "\n";
  await open();
  if (text() === given) { given = one; file = { ...fresh(), text: one }; fill(one); return; }
  // Something is typed already: the example goes under it, so nothing is lost.
  const had = text().trimEnd(), v = view();
  if (v) v.dispatch({ changes: { from: had.length, to: v.state.doc.length, insert: "\n\n" + one }, selection: { anchor: had.length + 2 }, scrollIntoView: true, userEvent: "input" });
  else { area.value = had + "\n\n" + one; changed(); }
}
addEventListener("hashchange", named);
named();

// ---------- Leaving ----------
addEventListener("beforeunload", (e) => { if (loose()) e.preventDefault(); });
// With unsaved text, this page's own links open beside it.
document.addEventListener("click", (e) => {
  const a = e.target.closest?.("a[href]");
  if (!a || out.contains(a) || a.getAttribute("href").startsWith("#")) return;
  if (loose()) { a.target = "_blank"; a.rel = "noopener"; } else a.removeAttribute("target");
});
// One line, once in this browser, when someone has written something and paused.
let pause = 0;
function pauseHint() {
  clearTimeout(pause);
  if (kept("told") || matchMedia("(pointer: coarse)").matches) return;
  pause = setTimeout(() => {
    if (!loose() || Math.abs(text().length - given.length) < 40) return;
    if (noteText.textContent) { pauseHint(); return; }
    keep("told", "1");
    note(say.keep);
  }, 6000);
}

// ---------- Loading ----------
// The example shows without any of this. The editor and Najm's code load once
// the page is up, or at the first touch where data is slow or being saved.
count();
const begin = () => { open(); boot(); if (!plain() && shown === null) recolor(); };
win.addEventListener("pointerdown", begin, { once: true });
win.addEventListener("focusin", begin, { once: true });
const net = navigator.connection;
if (!(net && (net.saveData || /2g|3g/.test(net.effectiveType || "")))) {
  const soon = () => (globalThis.requestIdleCallback || setTimeout)(begin);
  if (document.readyState === "complete") soon(); else addEventListener("load", soon, { once: true });
}
if (area.value !== example) changed();
