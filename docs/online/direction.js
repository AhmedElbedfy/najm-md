// The direction of the text: automatic, right to left or left to right.
// Code stays left to right in every one of them.
const FENCE = /^\s{0,3}(`{3,}|~{3,})/;

// inCode gives the numbers of the lines that are in a code block, with its first and last line.
export function inCode(doc) {
  const list = new Set();
  let open = null, n = 0;
  for (const text of doc.iterLines()) {
    n++;
    const sign = FENCE.exec(text)?.[1];
    if (open) { list.add(n); if (sign?.startsWith(open) && !text.trim().slice(sign.length).trim()) open = null; }
    else if (sign) { open = sign; list.add(n); }
  }
  return list;
}

// A ticked task opens with a Latin letter, the x in its box, so "each line goes by
// its first letter" would start an Arabic one on the left. This gives the direction
// of the words after the box, or nothing for any other line.
const TICKED = /^[\s>]*(?:[-+*]|\d{1,9}[.)])\s+\[[xX]\]\s/;
export function ticked(text) {
  const box = TICKED.exec(text)?.[0], first = box && /\p{L}/u.exec(text.slice(box.length))?.[0];
  return first && /[\u0590-\u08ff\ufb1d-\ufdff\ufe70-\ufefc]/.test(first) ? "rtl" : "";
}

// lines turns the editor's lines. The packed editor is the app's own and always
// goes line by line (dir="auto"), so this takes its plugin's place: for the other
// two on every line, and for automatic only on the lines that ticked() names.
export function lines(view, way) {
  const plugin = view?.plugins.map((p) => p.value).find((p) => p?.build && p.decorations);
  if (!plugin) return;
  const was = plugin.decorations, from = was.iter().value;
  delete plugin.build;
  if (from) {
    const line = (dir) => new from.constructor({ ...from.spec, attributes: { dir } });
    const auto = way === "auto", turned = line(way), code = line(auto ? way : "ltr"), right = line("rtl");
    let doc = null, list = null;
    plugin.build = (v) => {
      if (v.state.doc !== doc) { doc = v.state.doc; list = inCode(doc); }
      const ranges = [];
      for (const part of v.visibleRanges) for (let pos = part.from; pos <= part.to;) {
        const l = doc.lineAt(pos);
        if (ranges.at(-1)?.from !== l.from) ranges.push((list.has(l.number) ? code : auto && ticked(l.text) ? right : turned).range(l.from));
        pos = l.to + 1;
      }
      return was.constructor.of(ranges);
    };
  }
  plugin.decorations = plugin.build(view);
  view.dispatch({}); // draws them
}

// page turns the finished page. Code blocks and code in a line are set in online.css.
export function page(root, way) {
  if (way === "auto") return;
  for (const e of root.querySelectorAll("p, h1, h2, h3, h4, h5, h6, ul, ol, li, table, th, td, blockquote, section")) e.dir = way;
}

// paint makes picked words easy to see: in the editor's own colors the line
// they are in covers most of their mark.
export function paint(shadow) {
  if (!shadow?.adoptedStyleSheets || !globalThis.CSSStyleSheet?.prototype.replaceSync) return;
  const sheet = new CSSStyleSheet();
  sheet.replaceSync(`.cm-editor .cm-scroller .cm-activeLine{background-color:color-mix(in srgb,var(--mj-ink) 5%,transparent)}
.cm-editor .cm-scroller .cm-selectionLayer .cm-selectionBackground.cm-selectionBackground.cm-selectionBackground{background:color-mix(in srgb,var(--mj-accent) 22%,var(--mj-bg))}`);
  shadow.adoptedStyleSheets = [...shadow.adoptedStyleSheets, sheet];
}
