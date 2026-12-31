// Najm online: Najm's editor on one side and the finished page on the other.
// The text stays in this page. It is never put in an address, saved, logged or
// sent: the page's policy allows no connection that could carry it, except to
// the visitor counter, which this file never calls.
import { draw } from "./diagrams.js";

const ar = document.documentElement.lang === "ar";
const say = ar ? {
  editor: "نص Markdown", wait: "لحظة، تُحمَّل أداة نجم…", failed: "لم تُحمَّل أداة نجم. نصّك ما زال هنا: انسخه، ثم أعد تحميل الصفحة.",
  slow: "هذا النص ثقيل جدًا على هذه الصفحة. اختصره لتظهر النتيجة.", large: "النص أطول من ميجابايت واحد، وهو حد هذه الصفحة.",
  copy: "انسخ", copied: "نُسخ", copyText: "انسخ النص", noCopy: "المتصفح لم يسمح بالنسخ.", clear: "امسح الكل", undo: "أعد النص",
  done: "تمت", todo: "لم تتم", picture: "الرسم", text: "النص", image: "صورة", open: "افتحها في تبويب جديد", noImage: "لا تُعرض الصور في هذه الصفحة.", noLink: "روابط الملفات الأخرى تعمل في برنامج نجم فقط.",
  diagram: "رسم. زر «النص» يعرض نصّه.", cantDraw: "لا يمكن رسم هذا، فظهر نصّه.", line: "السطر", most: "تُرسم أول 100 رسمة فقط، وهذه تظهر نصًّا.", noMermaid: "لم تُحمَّل أداة الرسم. تحقق من الاتصال ثم عدّل النص.",
} : {
  editor: "Markdown text", wait: "One moment, Najm is loading…", failed: "Najm couldn’t load. Your text is still here: copy it, then reload the page.",
  slow: "This text is too heavy for this page. Shorten it to see the result.", large: "The text is longer than 1 MB, the limit of this page.",
  copy: "Copy", copied: "Copied", copyText: "Copy text", noCopy: "The browser didn’t allow copying.", clear: "Clear", undo: "Bring it back",
  done: "Done", todo: "Not done", picture: "Diagram", text: "Text", image: "Picture", open: "Open in a new tab", noImage: "This page doesn’t show pictures.", noLink: "Links to other files work only in the Najm app.",
  diagram: "Diagram. The Text button shows its text.", cantDraw: "This diagram can’t be drawn, so its text is shown.", line: "Line", most: "The first 100 diagrams are drawn. This one is shown as text.", noMermaid: "The drawing tool couldn’t load. Check the connection, then change the text.",
};
const $ = (id) => document.getElementById(id);
const tool = $("try"), area = $("text"), out = $("out"), msg = $("msg"), clear = $("clear");
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const button = (cls, text) => { const b = el("button", cls, text); b.type = "button"; return b; };
const tell = (text) => { if (msg.textContent !== text) msg.textContent = text; };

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
let ed = null, opening = null, typed = false;
const text = () => (ed ? ed.text() : area.value);
function open() {
  return opening ||= (async () => {
    let lib;
    try { lib = await import("./editor.js"); } catch { return; } // the plain box goes on working
    if (typed && document.activeElement === area) await new Promise((f) => area.addEventListener("blur", f, { once: true }));
    const here = document.activeElement === area, line = area.value.slice(0, area.selectionStart).split("\n").length;
    const box = el("div", "ed");
    area.before(box);
    const e = lib.create(box, { onChange: changed, onScroll: follow, onSelect() {} });
    e.show(e.state(area.value));
    box.shadowRoot.querySelector(".cm-content").setAttribute("aria-label", say.editor);
    area.hidden = true;
    ed = e;
    if (here) { ed.line(line); ed.focus(); }
  })();
}
function put(value) {
  if (ed) ed.replace(value); else area.value = value;
  changed();
}
function follow() {
  const room = out.scrollHeight - out.clientHeight;
  if (room > 0 && ed) out.scrollTop = ed.ratio() * room;
}
area.addEventListener("input", () => { typed = true; changed(); });

// ---------- Text to page ----------
let worker = null, ready = false, busy = 0, again = false, timer = 0, guard = 0, count = 0, before = null;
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
    if (data.html != null) { tell(""); shown = data.html; show(); } else tell(say.large);
    if (again) { again = false; ask(); }
  };
  worker.onerror = (e) => { e.preventDefault(); lost(); };
}
function stop() { clearTimeout(guard); worker?.terminate(); worker = null; busy = 0; again = false; }
function lost() { stop(); tell(say.failed); }
function watch() { clearTimeout(guard); guard = setTimeout(() => { stop(); tell(say.slow); }, 10000); }
function changed() {
  if (before !== null && text() !== "") { before = null; clear.textContent = say.clear; }
  clearTimeout(timer);
  timer = setTimeout(ask, 120);
}
function ask() {
  if (busy) { again = true; return; }
  boot();
  busy = ++count;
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
    if (/^#fn(ref\d*)?:\d+$/.test(to)) { a.dataset.to = to.slice(1); a.tabIndex = 0; a.setAttribute("role", "link"); } else a.title = say.noLink;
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
    const letter = /\p{L}/u.exec(e.textContent);
    if (letter) e.dir = /[\u0590-\u08ff\ufb1d-\ufdff\ufe70-\ufefc]/.test(letter[0]) ? "rtl" : "ltr";
  }
  const top = out.scrollTop;
  out.replaceChildren(...[...body.childNodes].map((n) => document.adoptNode(n)));
  draw(out, say, known);
  out.scrollTop = top;
}
const recolor = () => { if (shown !== null && out.querySelector(".diagram")) show(); };
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", recolor);
new MutationObserver(recolor).observe(document.documentElement, { attributeFilter: ["data-tone"] });

async function copy(b, value, name) {
  try { await navigator.clipboard.writeText(value); b.textContent = say.copied; } catch { tell(say.noCopy); return; }
  setTimeout(() => { b.textContent = name; }, 1500);
}
function jump(e) {
  const a = e.target.closest("a[data-to]");
  if (!a) return false;
  const to = [...out.querySelectorAll("[id]")].find((x) => x.id === a.dataset.to);
  to?.scrollIntoView({ block: "center" });
  return true;
}
out.addEventListener("click", (e) => {
  const b = e.target.closest(".copy:not(.flip)");
  if (b) copy(b, b.parentElement.querySelector("code")?.textContent || "", say.copy); else jump(e);
});
out.addEventListener("keydown", (e) => { if (e.key === "Enter") jump(e); });

// ---------- Buttons ----------
for (const b of tool.querySelectorAll("[data-do]")) b.addEventListener("click", async () => { await open(); ed?.format(b.dataset.do); });
$("copy").addEventListener("click", (e) => copy(e.currentTarget, text(), say.copyText));
clear.addEventListener("click", async () => {
  await open();
  if (before !== null) { const back = before; before = null; clear.textContent = say.clear; put(back); return; }
  if (!text()) return;
  const kept = text();
  put("");
  before = kept;
  clear.textContent = say.undo;
});
// "Try it" adds an example under what is already there, so nothing typed is lost.
async function add(more) {
  await open();
  const had = text().trimEnd(), from = had ? had.split("\n").length + 2 : 1;
  put((had ? had + "\n\n" : "") + more.trimEnd() + "\n");
  tool.scrollIntoView({ block: "start" });
  if (ed) { ed.line(from); ed.focus(); } else area.focus();
}
for (const b of document.querySelectorAll("[data-add]")) b.addEventListener("click", () => add(b.dataset.add));

// The guide opens an example here by its short name: online/#try-flowchart.
// The address holds only that name, and only names in examples.js do anything.
let given = example; // the text the page put there itself
async function named() {
  const name = /^#try-([a-z0-9-]{1,40})$/.exec(location.hash)?.[1];
  if (!name) return;
  let list;
  try { list = (await import("./examples.js")).default; } catch { return; }
  if (!Object.hasOwn(list, name)) return;
  const one = (ar && list[name].ar) || list[name].en;
  if (text() !== given) { await add(one); return; }
  await open();
  given = one.trimEnd() + "\n";
  put(given);
  tool.scrollIntoView({ block: "start" });
}
addEventListener("hashchange", named);
named();
addEventListener("beforeunload", (e) => { if (text().trim() && text() !== given) e.preventDefault(); });

// ---------- Loading ----------
// The example shows without any of this. The editor and Najm's code load once
// the page is up, or at the first touch where data is slow or being saved.
const begin = () => { open(); boot(); };
tool.addEventListener("pointerdown", begin, { once: true });
tool.addEventListener("focusin", begin, { once: true });
const net = navigator.connection;
if (!(net && (net.saveData || /2g|3g/.test(net.effectiveType || "")))) {
  const soon = () => (globalThis.requestIdleCallback || setTimeout)(begin);
  if (document.readyState === "complete") soon(); else addEventListener("load", soon, { once: true });
}
if (area.value !== example) changed();
