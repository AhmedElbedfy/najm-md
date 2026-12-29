// Mermaid diagrams in a document. Each one is drawn by the packed Mermaid
// (loaded at the first diagram) and shown as a picture: in a picture no script
// runs, no link works and nothing loads, whatever the diagram's text says.
import { el } from "./base.js";

const MOST = 100; // diagrams drawn in one document; the rest stay text
let lib = null;
let turn = 0;               // grows when the page shows something else
let busy = Promise.resolve();
const done = new Map();     // colors + text -> drawn, so typing redraws only what changed

function look() {
  const s = getComputedStyle(document.documentElement);
  const v = (n) => s.getPropertyValue("--mj-" + n).trim();
  const dark = s.colorScheme === "dark";
  return {
    dark, font: v("ui-font"), bg: v("bg"), box: v("panel"), side: v("side"), code: v("code"), ink: v("ink"), muted: v("muted"),
    sets: SETS[dark ? "dark" : "light"],
  };
}
// Colors for the parts of a pie, a git graph or a mind map: twelve that stay
// apart, light ones under dark text and dark ones under light text.
const LIGHT = ["#cfe0fb", "#fbe3b0", "#cdeccf", "#f8d0d0", "#e0d4f7", "#c6ebe8", "#f9d9bf", "#e3e6ea", "#f5cfe4", "#dfe9b4", "#c9dcec", "#ead9c6"];
const DARK = ["#1f4277", "#6b4a07", "#1c5a2c", "#7a2626", "#4a3480", "#125a56", "#74400f", "#434a54", "#702650", "#4d5a10", "#1d5069", "#5c4527"];
const sets = (list, ink) => ({ cScale: list, cScaleLabel: list.map(() => ink), git: list.slice(0, 8), gitBranchLabel: list.slice(0, 8).map(() => ink), seriesColorArray: list, plotColorArray: list });
const SETS = { light: sets(LIGHT, "#141414"), dark: sets(DARK, "#ffffff") };

// draw replaces the diagrams in root, one after the other, and leaves the
// page free in between.
export function draw(root) {
  const mine = ++turn;
  const all = [...root.querySelectorAll("pre > code.language-mermaid")].map((c) => c.parentElement);
  if (!all.length) return;
  const colors = look(), key = JSON.stringify(colors);
  const rest = [];
  all.forEach((pre, i) => {
    const text = pre.querySelector("code").textContent;
    if (i >= MOST) { note(pre, `Najm draws the first ${MOST} diagrams of a document. This one is shown as text.`); return; }
    const had = done.get(key + text);
    if (had) show(pre, had); // at once, so the page doesn't jump while you type
    else rest.push([pre, text]);
  });
  if (!rest.length) return;
  busy = busy.then(async () => {
    for (const [pre, text] of rest) {
      if (mine !== turn) return;
      const r = await one(text, colors);
      if (mine !== turn) return;
      done.set(key + text, r);
      if (done.size > 200) done.delete(done.keys().next().value);
      show(pre, r);
      await new Promise((f) => setTimeout(f));
    }
  });
}

async function one(text, colors) {
  try {
    lib ||= await import("./vendor/diagram.js");
    const r = await lib.draw(text, colors);
    return { url: "data:image/svg+xml;charset=utf-8," + encodeURIComponent(r.svg), width: Math.ceil(r.width), height: Math.ceil(r.height), type: r.type };
  } catch (e) {
    const m = /^(?:Error at )?(line \d+)(?:, column \d+)?:\s*(.+)/i.exec(String(e?.message || "").split("\n")[0]);
    return { why: m ? `${m[1][0].toUpperCase()}${m[1].slice(1)}: ${m[2]}` : String(e?.message || "").split("\n")[0].slice(0, 300) };
  }
}

function note(pre, text) { pre.after(el("p", "mermaid-note", text)); }

function show(pre, r) {
  if (!pre.isConnected) return;
  if (!r.url) { note(pre, "This diagram can't be drawn, so its text is shown. " + (r.why || "")); return; }
  const box = el("figure", "diagram");
  const img = el("img");
  img.alt = "Diagram (" + r.type.replace(/-v2$|-beta$/, "").replace(/Diagram$/, "") + "). Its text can be shown with the Text button.";
  img.width = r.width;
  img.height = r.height;
  img.addEventListener("error", () => { box.replaceWith(pre); note(pre, "This diagram can't be shown, so its text is."); });
  img.src = r.url;
  const flip = el("button", "copy flip", "Text");
  flip.type = "button";
  flip.title = "Show the text of this diagram";
  flip.setAttribute("aria-pressed", "false");
  flip.addEventListener("click", (e) => {
    e.stopPropagation();
    const on = pre.hidden;
    pre.hidden = !on;
    img.hidden = on;
    flip.textContent = on ? "Diagram" : "Text";
    flip.setAttribute("aria-pressed", String(on));
  });
  pre.replaceWith(box);
  pre.hidden = true;
  box.append(img, pre, flip);
}

// ready resolves when every diagram on the page is drawn, for printing.
export async function ready(root) {
  await busy;
  await Promise.all([...root.querySelectorAll(".diagram img")].map((i) => i.decode?.().catch(() => {})));
}

// wipe forgets every drawn diagram, for a file that locks.
export function wipe() { turn++; done.clear(); lib?.forget(); }
