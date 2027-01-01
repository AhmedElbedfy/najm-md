// The diagrams in the result. The same rules as in the app
// (frontend/dist/diagrams.js): Mermaid runs with its strict settings, gives
// text, and that text is shown as a picture, where no script runs, no link
// works and nothing loads. Mermaid is fetched at the first diagram that needs it.
const MOST = 100;
let lib = null, turn = 0, busy = Promise.resolve();
const done = new Map();

const LIGHT = ["#cfe0fb", "#fbe3b0", "#cdeccf", "#f8d0d0", "#e0d4f7", "#c6ebe8", "#f9d9bf", "#e3e6ea", "#f5cfe4", "#dfe9b4", "#c9dcec", "#ead9c6"];
const DARK = ["#1f4277", "#6b4a07", "#1c5a2c", "#7a2626", "#4a3480", "#125a56", "#74400f", "#434a54", "#702650", "#4d5a10", "#1d5069", "#5c4527"];
const sets = (list, ink) => ({ cScale: list, cScaleLabel: list.map(() => ink), git: list.slice(0, 8), gitBranchLabel: list.slice(0, 8).map(() => ink), seriesColorArray: list, plotColorArray: list });

export const isDark = () => getComputedStyle(document.documentElement).colorScheme === "dark";
function look() {
  const s = getComputedStyle(document.documentElement), dark = isDark();
  const v = (n) => s.getPropertyValue("--mj-" + n).trim();
  return { dark, font: "Arial, sans-serif", bg: v("bg"), box: v("side"), side: v("side"), code: v("code"), ink: v("ink"), muted: v("muted"), sets: dark ? sets(DARK, "#ffffff") : sets(LIGHT, "#141414") };
}

// draw replaces the diagrams in root. known holds the example's diagram, which
// was drawn before, so it needs no Mermaid. after runs once all of them are in.
export function draw(root, say, known, after) {
  const mine = ++turn, colors = look(), key = JSON.stringify(colors), rest = [];
  [...root.querySelectorAll("pre > code.language-mermaid")].forEach((code, i) => {
    const pre = code.parentElement, text = code.textContent;
    if (i >= MOST) { note(pre, say.most); return; }
    const had = text === known?.text ? { ...known, url: colors.dark ? known.dark : known.light } : done.get(key + text);
    if (had) show(pre, had, say); // at once, so the page doesn't jump while you type
    else rest.push([pre, text]);
  });
  if (!rest.length) { after?.(); return; }
  busy = busy.then(async () => {
    for (const [pre, text] of rest) {
      if (mine !== turn) return;
      const r = await one(text, colors, say);
      if (mine !== turn) return;
      if (!r.again) done.set(key + text, r);
      if (done.size > 200) done.delete(done.keys().next().value);
      show(pre, r, say);
      await new Promise((f) => setTimeout(f));
    }
    if (mine === turn) after?.();
  });
}

async function one(text, colors, say) {
  try { lib ||= await import("./diagram.js"); } catch { return { why: say.noMermaid, again: true }; }
  try {
    const r = await lib.draw(text, colors);
    return { url: "data:image/svg+xml;charset=utf-8," + encodeURIComponent(r.svg), width: Math.ceil(r.width), height: Math.ceil(r.height) };
  } catch (e) {
    const first = String(e?.message || "").split("\n")[0], m = /^(?:Error at )?line (\d+)(?:, column \d+)?:\s*(.+)/i.exec(first);
    return { why: m ? `${say.line} ${m[1]}: ${m[2]}` : first.slice(0, 300) };
  }
}

function note(pre, text) {
  const p = document.createElement("p");
  p.className = "mermaid-note";
  p.dir = "auto";
  p.textContent = text;
  pre.after(p);
}

function show(pre, r, say) {
  if (!pre.isConnected) return;
  if (!r.url) { note(pre, say.cantDraw + " " + (r.why || "")); return; }
  const box = document.createElement("figure"), img = document.createElement("img"), flip = document.createElement("button");
  box.className = "diagram";
  img.alt = r.alt || say.diagram;
  img.width = r.width;
  img.height = r.height;
  img.addEventListener("error", () => { if (box.isConnected) { box.replaceWith(pre); pre.hidden = false; note(pre, say.cantDraw); } });
  img.src = r.url;
  flip.className = "copy flip";
  flip.type = "button";
  flip.textContent = say.text;
  flip.addEventListener("click", () => {
    const on = pre.hidden;
    pre.hidden = !on;
    img.hidden = on;
    flip.textContent = on ? say.picture : say.text;
  });
  pre.replaceWith(box);
  pre.hidden = true;
  box.append(img, pre, flip);
}
