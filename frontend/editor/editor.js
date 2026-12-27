// Najm's editor: CodeMirror 6 with Markdown colors, line numbers and find.
// build.mjs packs this file and its libraries into frontend/dist/vendor/editor.js.
import { EditorState, EditorSelection, Transaction, Prec, RangeSetBuilder } from "@codemirror/state";
import { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, drawSelection, dropCursor, Decoration, ViewPlugin } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { Language, defineLanguageFacet, HighlightStyle, syntaxHighlighting, syntaxTree, indentUnit } from "@codemirror/language";
import { search, searchKeymap, highlightSelectionMatches } from "@codemirror/search";
import { parser, GFM } from "@lezer/markdown";
import { tags as t } from "@lezer/highlight";

const markdown = new Language(defineLanguageFacet({ commentTokens: { block: { open: "<!--", close: "-->" } } }), parser.configure(GFM), [], "markdown");

// Every color is a theme variable, so the editor follows Najm's theme.
const colors = HighlightStyle.define([
  { tag: t.heading, color: "var(--mj-accent)", fontWeight: "700" },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through" },
  { tag: [t.link, t.url], color: "var(--mj-accent)" },
  { tag: t.monospace, color: "var(--mj-good)" },
  { tag: t.quote, color: "var(--mj-muted)" },
  { tag: [t.processingInstruction, t.contentSeparator, t.labelName, t.comment], color: "var(--mj-muted)" },
]);
const look = EditorView.theme({
  "&": { height: "100%", backgroundColor: "var(--mj-bg)", color: "var(--mj-ink)", fontSize: "14px" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: 'ui-monospace,"Cascadia Code",Consolas,"Segoe UI",monospace', lineHeight: "1.6" },
  ".cm-content": { padding: "16px 0 60px", caretColor: "var(--mj-ink)" },
  ".cm-line": { padding: "0 16px 0 10px" },
  ".cm-gutters": { backgroundColor: "var(--mj-side)", color: "var(--mj-muted)", border: "none", borderRight: "1px solid var(--mj-line)" },
  ".cm-activeLine": { backgroundColor: "color-mix(in srgb, var(--mj-accent) 8%, transparent)" },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--mj-ink)" },
  ".cm-cursor": { borderLeftColor: "var(--mj-ink)", borderLeftWidth: "2px" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": { backgroundColor: "color-mix(in srgb, var(--mj-accent) 30%, transparent)" },
  ".cm-selectionMatch": { backgroundColor: "color-mix(in srgb, var(--mj-accent) 18%, transparent)" },
  ".cm-searchMatch": { backgroundColor: "color-mix(in srgb, var(--mj-accent) 30%, transparent)", outline: "1px solid var(--mj-accent)" },
  ".cm-searchMatch-selected": { backgroundColor: "color-mix(in srgb, var(--mj-accent) 55%, transparent)" },
  ".cm-panels": { backgroundColor: "var(--mj-panel)", color: "var(--mj-ink)", borderTop: "1px solid var(--mj-line)" },
  ".cm-panel.cm-search": { padding: "8px 28px 8px 10px", fontSize: "13px" },
  ".cm-panel.cm-search input[type=text], .cm-panel.cm-search .cm-button, .cm-textfield": { font: "inherit", backgroundColor: "var(--mj-bg)", backgroundImage: "none", color: "var(--mj-ink)", border: "1px solid var(--mj-line)", borderRadius: "6px", padding: "3px 8px" },
  ".cm-panel.cm-search [name=close]": { color: "var(--mj-ink)", fontSize: "18px", cursor: "pointer" },
});

// Each line runs in its own direction, so Arabic reads right to left.
const autoDir = Decoration.line({ attributes: { dir: "auto" } });
const direction = ViewPlugin.fromClass(class {
  constructor(view) { this.decorations = this.build(view); }
  update(u) { if (u.docChanged || u.viewportChanged) this.decorations = this.build(u.view); }
  build(view) {
    const b = new RangeSetBuilder();
    for (const { from, to } of view.visibleRanges) {
      for (let pos = from; pos <= to;) {
        const line = view.state.doc.lineAt(pos);
        b.add(line.from, line.from, autoDir);
        pos = line.to + 1;
      }
    }
    return b.finish();
  }
}, { decorations: (v) => v.decorations });

function inCode(state, pos) {
  for (let n = syntaxTree(state).resolveInner(pos, -1); n; n = n.parent) if (/^(FencedCode|CodeBlock)$/.test(n.name)) return true;
  return false;
}

// Enter in a list or quote starts the next item; on an empty item it ends the list.
function nextItem({ state, dispatch }) {
  const r = state.selection.main;
  if (state.selection.ranges.length > 1 || !r.empty || inCode(state, r.head)) return false;
  const line = state.doc.lineAt(r.head);
  const m = /^(\s*)(?:([-*+])|(\d{1,9})([.)])|(>))( +)(\[[ xX]\] +)?/.exec(line.text);
  if (!m || r.head < line.from + m[0].length) return false;
  if (line.text.trim() === m[0].trim()) {
    dispatch(state.update({ changes: { from: line.from, to: line.to }, scrollIntoView: true, userEvent: "delete" }));
    return true;
  }
  const mark = m[2] || (m[3] ? Number(m[3]) + 1 + m[4] : m[5]);
  const add = "\n" + m[1] + mark + m[6] + (m[7] ? "[ ] " : "");
  dispatch(state.update({ changes: { from: r.head, insert: add }, selection: { anchor: r.head + add.length }, scrollIntoView: true, userEvent: "input" }));
  return true;
}

// Ctrl+B and Ctrl+I put marks around the selection, or take them away.
const wrap = (mark) => ({ state, dispatch }) => {
  dispatch(state.update(state.changeByRange((r) => {
    const n = mark.length;
    if (state.sliceDoc(r.from - n, r.from) === mark && state.sliceDoc(r.to, r.to + n) === mark) {
      return { changes: [{ from: r.from - n, to: r.from }, { from: r.to, to: r.to + n }], range: EditorSelection.range(r.from - n, r.to - n) };
    }
    return { changes: [{ from: r.from, insert: mark }, { from: r.to, insert: mark }], range: EditorSelection.range(r.from + n, r.to + n) };
  }), { userEvent: "input" }));
  return true;
};

// create puts an editor into host. It lives in a shadow root: there
// CodeMirror adds its styles as style sheet objects, which Najm's strict CSP
// allows, instead of inline <style> elements, which it blocks.
export function create(host, { onChange, onScroll }) {
  const root = host.attachShadow({ mode: "open" });
  const extensions = [
    lineNumbers(), highlightActiveLine(), highlightActiveLineGutter(), highlightSpecialChars(), history(), drawSelection(), dropCursor(),
    EditorState.allowMultipleSelections.of(true), EditorView.lineWrapping, EditorView.perLineTextDirection.of(true), direction,
    indentUnit.of("  "), markdown, syntaxHighlighting(colors), look, search({ top: false }), highlightSelectionMatches(),
    Prec.high(keymap.of([{ key: "Enter", run: nextItem }, { key: "Mod-b", run: wrap("**") }, { key: "Mod-i", run: wrap("*") }])),
    keymap.of([...defaultKeymap, ...searchKeymap, ...historyKeymap, indentWithTab]),
    // Nothing typed may leave the PC: no spelling, suggestion or translation service.
    EditorView.contentAttributes.of({ "aria-label": "Editor", spellcheck: "false", autocorrect: "off", autocapitalize: "off", writingsuggestions: "false", translate: "no" }),
    EditorView.updateListener.of((u) => { if (u.docChanged && !u.transactions.some((x) => x.annotation(Transaction.remote))) onChange(); }),
    EditorView.domEventHandlers({ scroll: () => { onScroll(); } }),
  ];
  const fresh = (text) => EditorState.create({ doc: text, extensions });
  const view = new EditorView({ state: fresh(""), root, parent: root });
  return {
    // A document's state holds its text, cursor and undo steps.
    state: fresh,
    show: (state) => view.setState(state),
    current: () => view.state,
    text: () => view.state.doc.toString(),
    replace: (text) => view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: text } }),
    focus: () => view.focus(),
    // How far down the user is, from 0 to 1, to move the preview along.
    ratio: () => { const s = view.scrollDOM, h = s.scrollHeight - s.clientHeight; return h > 0 ? s.scrollTop / h : 0; },
    line: (n) => { const l = view.state.doc.line(Math.min(Math.max(1, n), view.state.doc.lines)); view.dispatch({ selection: { anchor: l.from }, effects: EditorView.scrollIntoView(l.from, { y: "center" }) }); },
  };
}
