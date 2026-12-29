// Najm's editor: CodeMirror 6 with Markdown colors, line numbers and find.
// build.mjs packs this file and its libraries into frontend/dist/vendor/editor.js.
import { EditorState, Transaction, Prec, RangeSetBuilder } from "@codemirror/state";
import { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, drawSelection, dropCursor, Decoration, ViewPlugin } from "@codemirror/view";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { HighlightStyle, syntaxHighlighting, syntaxTree, indentUnit } from "@codemirror/language";
import { search, searchKeymap, highlightSelectionMatches, openSearchPanel } from "@codemirror/search";
import { tags as t } from "@lezer/highlight";
import { markdown } from "./markdown.js";
import { words, info } from "./count.js";
import * as format from "./format.js";

// Every color is a theme variable, so the editor follows Najm's theme.
const colors = HighlightStyle.define([
  { tag: t.heading, color: "var(--mj-accent)", fontWeight: "700" },
  { tag: t.strong, fontWeight: "700" },
  { tag: t.emphasis, fontStyle: "italic" },
  { tag: t.strikethrough, textDecoration: "line-through" },
  { tag: [t.link, t.url], color: "var(--mj-accent)", textDecoration: "underline", textUnderlineOffset: "2px" },
  { tag: t.monospace, color: "var(--mj-good)" },
  { tag: t.quote, color: "var(--mj-muted)" },
  { tag: [t.processingInstruction, t.contentSeparator, t.labelName, t.comment], color: "var(--mj-muted)" },
]);
const look = EditorView.theme({
  "&": { height: "100%", backgroundColor: "var(--mj-bg)", color: "var(--mj-ink)", fontSize: "calc(14px * var(--najm-zoom, 1))" },
  "&.cm-focused": { outline: "none" },
  ".cm-scroller": { fontFamily: 'ui-monospace,"Cascadia Code",Consolas,"Segoe UI",monospace', lineHeight: "1.6" },
  ".cm-content": { padding: "16px 0 60px", caretColor: "var(--mj-ink)" },
  ".cm-line": { padding: "0 16px 0 10px" },
  ".cm-gutters": { backgroundColor: "var(--mj-bg)", color: "var(--mj-muted)", border: "none", borderRight: "1px solid var(--mj-line)" },
  ".cm-activeLine": { backgroundColor: "color-mix(in srgb, var(--mj-hl) 75%, transparent)" },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--mj-ink)" },
  ".cm-cursor": { borderLeftColor: "var(--mj-ink)", borderLeftWidth: "2px" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground": { backgroundColor: "var(--mj-sel)" },
  ".cm-selectionMatch": { backgroundColor: "color-mix(in srgb, var(--mj-sel) 60%, transparent)" },
  ".cm-searchMatch, .cm-searchMatch *": { backgroundColor: "var(--mj-sel)", color: "var(--mj-selink)" },
  ".cm-searchMatch": { outline: "1px solid var(--mj-accent)" },
  ".cm-searchMatch-selected, .cm-searchMatch-selected *": { backgroundColor: "var(--mj-accent)", color: "var(--mj-onacc)" },
  "& ::placeholder": { color: "var(--mj-muted)", opacity: 1 },
  ".cm-panels": { backgroundColor: "var(--mj-panel)", color: "var(--mj-ink)", borderTop: "1px solid var(--mj-line)" },
  ".cm-panel.cm-search": { padding: "8px 28px 8px 10px", fontSize: "13px" },
  ".cm-panel.cm-search input[type=text], .cm-panel.cm-search .cm-button, .cm-textfield": { font: "inherit", backgroundColor: "var(--mj-bg)", backgroundImage: "none", color: "var(--mj-ink)", border: "1px solid var(--mj-ctl)", borderRadius: "6px", padding: "3px 8px" },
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

// What the page can ask for by name, for its toolbar.
const commands = {
  bold: format.inline("bold"), italic: format.inline("italic"), code: format.inline("code"),
  h1: format.heading(1), h2: format.heading(2), h3: format.heading(3), text: format.heading(0),
  block: format.codeBlock, link: format.link, list: format.list, quote: format.quote, table: format.table,
};

// create puts an editor into host. It lives in a shadow root: there
// CodeMirror adds its styles as style sheet objects, which Najm's strict CSP
// allows, instead of inline <style> elements, which it blocks.
export function create(host, { onChange, onScroll, onSelect }) {
  const root = host.attachShadow({ mode: "open" });
  const extensions = [
    lineNumbers(), highlightActiveLine(), highlightActiveLineGutter(), highlightSpecialChars(), history(), drawSelection(), dropCursor(),
    EditorState.allowMultipleSelections.of(true), EditorView.lineWrapping, EditorView.perLineTextDirection.of(true), direction,
    indentUnit.of("  "), markdown, words, format.opened, syntaxHighlighting(colors), look, search({ top: false }), highlightSelectionMatches(),
    Prec.high(keymap.of([{ key: "Enter", run: nextItem }, { key: "Mod-b", run: commands.bold }, { key: "Mod-i", run: commands.italic }])),
    keymap.of([...defaultKeymap, ...searchKeymap, ...historyKeymap, indentWithTab]),
    // Nothing typed may leave the PC: no spelling, suggestion or translation service.
    EditorView.contentAttributes.of({ "aria-label": "Editor", spellcheck: "false", autocorrect: "off", autocapitalize: "off", writingsuggestions: "false", translate: "no" }),
    EditorView.updateListener.of((u) => { if (u.docChanged && !u.transactions.some((x) => x.annotation(Transaction.remote))) onChange(); if (u.docChanged || u.selectionSet) onSelect(); }),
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
    format: (name) => { commands[name](view); view.focus(); },
    // For the toolbar and the status bar.
    active: () => format.active(view.state),
    info: () => info(view.state),
    find: () => openSearchPanel(view),
    measure: () => view.requestMeasure(), // after the page changed its size or zoom
    // How far down the user is, from 0 to 1, to move the preview along.
    ratio: () => { const s = view.scrollDOM, h = s.scrollHeight - s.clientHeight; return h > 0 ? s.scrollTop / h : 0; },
    line: (n) => { const l = view.state.doc.line(Math.min(Math.max(1, n), view.state.doc.lines)); view.dispatch({ selection: { anchor: l.from }, effects: EditorView.scrollIntoView(l.from, { y: "center" }) }); },
  };
}
