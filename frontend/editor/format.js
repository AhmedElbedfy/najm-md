// What the formatting buttons do. Every function is a CodeMirror command:
// one change, so one Ctrl+Z takes it back.
import { EditorSelection, StateEffect, StateField } from "@codemirror/state";
import { ensureSyntaxTree, syntaxTree } from "@codemirror/language";
import { isolateHistory } from "@codemirror/commands";

const NODE = { bold: "StrongEmphasis", italic: "Emphasis", code: "InlineCode" };
const MARK = { bold: "**", italic: "*", code: "`" };
// What a line can start with before its text: quote, heading, list, task.
const PREFIX = /^(?:[ \t]*(?:>[ \t]?|#{1,6}[ \t]+|(?:[-*+]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?))*[ \t]*/;
const ITEM = /^([ \t]*)(?:([-*+])|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?/;
const QUOTE = /^ {0,3}>[ \t]?/;
const HEAD = /^ {0,3}(#{1,6})(?:[ \t]+|$)/;

// opened is where marks were put around nothing, for words still to come.
// While they are being typed, the same button ends them instead of taking
// them off. Moving the cursor ends that.
const setOpened = StateEffect.define();
export const opened = StateField.define({
  create: () => -1,
  update(at, tr) {
    for (const e of tr.effects) if (e.is(setOpened)) return e.value;
    return at < 0 || !tr.docChanged ? -1 : tr.changes.mapPos(at, -1);
  },
});

const treeTo = (state, pos) => ensureSyntaxTree(state, pos, 200) || syntaxTree(state);

function apply({ state, dispatch }, changes, select, effects) {
  const cs = state.changes(changes);
  if (cs.empty && !select) return true;
  dispatch(state.update({
    changes: cs, selection: select ? select(cs) : state.selection.map(cs), scrollIntoView: true,
    userEvent: "input.format", annotations: isolateHistory.of("full"), effects,
  }));
  return true;
}

// around finds the node of a kind that holds from..to.
function around(tree, name, from, to) {
  for (const side of [1, -1]) {
    for (let n = tree.resolveInner(side > 0 ? from : to, side); n; n = n.parent) {
      if (n.name === name && n.from <= from && n.to >= to) return n;
    }
  }
  return null;
}
const within = (tree, pos, names) => {
  for (const side of [1, -1]) for (let n = tree.resolveInner(pos, side); n; n = n.parent) if (names.includes(n.name)) return n;
  return null;
};
const CODE = ["FencedCode", "CodeBlock"];

// marks are the changes that take a node's own marks away.
function marks(state, n) {
  let a = n.firstChild, b = n.lastChild;
  if (!a || !b || a.from === b.from) return [];
  let x = a.to, y = b.from;
  if (n.name === "InlineCode" && y - x > 2 && state.sliceDoc(x, x + 1) === " " && state.sliceDoc(y - 1, y) === " ") { x++; y--; }
  return [{ from: a.from, to: x }, { from: y, to: b.to }];
}

// pieces cuts a selection into the parts that can carry marks: line by line,
// without list or heading signs, cell by cell in a table, no spaces around.
function pieces(state, tree, r) {
  const out = [];
  for (let pos = r.from; pos <= r.to;) {
    const line = state.doc.lineAt(pos);
    pos = line.to + 1;
    let from = Math.max(r.from, line.from + PREFIX.exec(line.text)[0].length);
    const to = Math.min(r.to, line.to);
    if (from >= to || within(tree, from, CODE)) continue;
    const text = state.sliceDoc(from, to);
    const cells = within(tree, from, ["Table"]) ? text.split("|") : [text];
    if (cells.length > 1 && cells.every((c) => /^[\s:-]*$/.test(c))) continue; // the line under a table's head
    for (const c of cells) {
      const a = from + (c.length - c.trimStart().length), b = from + c.trimEnd().length;
      if (a < b) out.push({ from: a, to: b });
      from += c.length + 1;
    }
  }
  return out;
}

// inline puts bold, italic or code on the selection, or takes it off when all
// of it has it already. Without a selection it works on the word at the cursor.
export const inline = (kind) => (target) => {
  const { state } = target;
  const name = NODE[kind], mark = MARK[kind];
  const tree = treeTo(state, state.selection.ranges[state.selection.ranges.length - 1].to);
  const changes = [], done = new Set();
  const main = state.selection.main;

  if (state.selection.ranges.length === 1 && main.empty) {
    const at = main.head, n = mark.length;
    if (within(tree, at, CODE)) return true;
    const node = around(tree, name, at, at);
    if (node && at > node.from && at < node.to) {
      if (at === node.lastChild.from && state.field(opened) === node.from) return apply(target, [], () => EditorSelection.cursor(node.to));
      return apply(target, marks(state, node));
    }
    const left = state.sliceDoc(at - n, at), right = state.sliceDoc(at, at + n);
    const single = kind !== "italic" || (state.sliceDoc(at - 2, at) !== "**" && state.sliceDoc(at, at + 2) !== "**");
    if (left === mark && right === mark && single) return apply(target, [{ from: at - n, to: at + n }]); // nothing typed in between
    const word = state.wordAt(at);
    if (!word) return apply(target, [{ from: at, insert: mark + mark }], () => EditorSelection.cursor(at + n), setOpened.of(at));
    const side = at === word.from ? 1 : -1;
    return apply(target, [{ from: word.from, insert: mark }, { from: word.to, insert: mark }], (cs) => EditorSelection.cursor(cs.mapPos(at, side)));
  }

  const parts = state.selection.ranges.flatMap((r) => (r.empty ? [] : pieces(state, tree, r)));
  if (!parts.length) return true;
  const has = parts.map((p) => around(tree, name, p.from, p.to));
  const off = has.every(Boolean);
  parts.forEach((p, i) => {
    if (off) {
      if (!done.has(has[i].from)) changes.push(...marks(state, has[i]));
      done.add(has[i].from);
      return;
    }
    if (has[i]) return;
    let { from, to } = p;
    tree.iterate({ from, to, enter: (n) => { // parts of it that have it already
      if (n.name !== name || n.to <= p.from || n.from >= p.to || done.has(n.from)) return;
      done.add(n.from);
      changes.push(...marks(state, n.node));
      from = Math.min(from, n.from);
      to = Math.max(to, n.to);
    } });
    let sign = mark, pad = "";
    if (kind === "code") {
      const text = state.sliceDoc(from, to);
      while (text.includes(sign)) sign += "`";
      if (/^`|`$/.test(text)) pad = " ";
    }
    changes.push({ from, insert: sign + pad }, { from: to, insert: pad + sign });
  });
  return apply(target, changes, (cs) => EditorSelection.create(state.selection.ranges.map((r) => {
    if (r.empty) return r.map(cs);
    const a = cs.mapPos(r.from, 1), b = Math.max(a, cs.mapPos(r.to, -1));
    return r.head < r.anchor ? EditorSelection.range(b, a) : EditorSelection.range(a, b);
  }), state.selection.mainIndex));
};

// lines are the lines the selection touches.
function lines(state) {
  const out = new Map();
  for (const r of state.selection.ranges) {
    for (let pos = r.from; pos <= r.to;) {
      const l = state.doc.lineAt(pos);
      if (l.from !== r.to || r.empty) out.set(l.from, l); // not a line it only ends in front of
      pos = l.to + 1;
    }
  }
  return [...out.values()];
}
const filled = (ls) => (ls.length > 1 ? ls.filter((l) => l.text.trim()) : ls);
const keep = (state) => (cs) => state.selection.map(cs, 1);

// A line right below a list or quote would become part of it.
function gap(state, last, own) {
  if (last.number === state.doc.lines) return [];
  const next = state.doc.line(last.number + 1).text;
  return !next.trim() || own.test(next) || /^\s*(#{1,6}\s|>|```|~~~|\|)/.test(next) ? [] : [{ from: last.to, insert: "\n" }];
}

// heading makes the lines headings of a level, or plain text again when they
// are (level 0 always does that).
export const heading = (level) => (target) => {
  const ls = filled(lines(target.state));
  const now = ls.map((l) => HEAD.exec(l.text));
  const off = !level || now.every((m) => m?.[1].length === level);
  return apply(target, ls.map((l, i) => ({ from: l.from, to: l.from + (now[i]?.[0].length || 0), insert: off ? "" : "#".repeat(level) + " " })), keep(target.state));
};

export function list(target) {
  const { state } = target;
  const ls = filled(lines(state));
  if (!ls.length) return true;
  const now = ls.map((l) => ITEM.exec(l.text));
  const off = now.every((m) => m?.[2]);
  const changes = ls.map((l, i) => {
    const indent = /^[ \t]*/.exec(l.text)[0].length;
    if (off) return { from: l.from + now[i][1].length, to: l.from + now[i][0].length };
    if (now[i]?.[2]) return { from: l.from };
    return now[i] ? { from: l.from + indent, to: l.from + now[i][0].length, insert: "- " } : { from: l.from + indent, insert: "- " };
  });
  return apply(target, off ? changes : [...changes, ...gap(state, ls[ls.length - 1], ITEM)], keep(state));
}

export function quote(target) {
  const { state } = target;
  const ls = lines(state);
  const off = ls.every((l) => QUOTE.test(l.text));
  const changes = ls.map((l) => (off ? { from: l.from, to: l.from + QUOTE.exec(l.text)[0].length } : { from: l.from, insert: "> " }));
  return apply(target, off ? changes : [...changes, ...gap(state, ls[ls.length - 1], QUOTE)], keep(state));
}

export function codeBlock(target) {
  const { state } = target;
  const { from, to } = state.selection.main;
  const node = within(treeTo(state, to), from, ["FencedCode"]);
  if (node) { // take the fences away, keep what is inside
    const first = state.doc.lineAt(node.from), last = state.doc.lineAt(node.to);
    const closed = last.number > first.number && /^\s*(`{3,}|~{3,})\s*$/.test(last.text);
    const cut = [{ from: first.from, to: Math.min(first.to + 1, state.doc.length) }];
    if (closed) cut.push(last.number > first.number + 1 ? { from: last.from - 1, to: last.to } : { from: last.from, to: last.to });
    return apply(target, cut);
  }
  const a = state.doc.lineAt(from);
  let b = state.doc.lineAt(to);
  if (b.from === to && b.number > a.number) b = state.doc.line(b.number - 1);
  let fence = "```";
  while (state.sliceDoc(a.from, b.to).includes(fence)) fence += "`";
  return apply(target, [{ from: a.from, insert: fence + "\n" }, { from: b.to, insert: "\n" + fence }],
    () => { const add = fence.length + 1; return from === to ? EditorSelection.cursor(from + add) : EditorSelection.range(from + add, Math.min(to, b.to) + add); });
}

export function link(target) {
  const { state } = target;
  const { from, to } = state.selection.main;
  const tree = treeTo(state, to);
  if (within(tree, from, CODE)) return true;
  const node = around(tree, "Link", from, to);
  const url = node?.getChild("URL");
  if (url) return apply(target, [], () => EditorSelection.range(url.from, url.to)); // it is one: go to its address
  const text = state.sliceDoc(from, to);
  if (/^(https?:\/\/|mailto:)\S+$/i.test(text)) { // an address: ask for the words
    return apply(target, [{ from, insert: "[text](" }, { from: to, insert: ")" }], () => EditorSelection.range(from + 1, from + 5));
  }
  if (/\n\s*\n/.test(text)) return true; // a link can't hold two paragraphs
  const words = text || "text";
  return apply(target, [{ from, to, insert: `[${words}](address)` }],
    () => (text ? EditorSelection.range(from + words.length + 3, from + words.length + 10) : EditorSelection.range(from + 1, from + 5)));
}

const TABLE = "| Column 1 | Column 2 | Column 3 |\n| --- | --- | --- |\n|  |  |  |\n|  |  |  |";
export function table(target) {
  const { state } = target;
  const at = state.selection.main.to;
  const inside = within(treeTo(state, at), at, ["Table", ...CODE]);
  const line = state.doc.lineAt(inside ? inside.to : at); // below the table or code the cursor is in
  const before = line.text.trim() ? "\n\n" : line.number > 1 && state.doc.line(line.number - 1).text.trim() ? "\n" : "";
  const after = line.number < state.doc.lines && state.doc.line(line.number + 1).text.trim() ? "\n" : "";
  const start = line.to + before.length;
  return apply(target, [{ from: line.to, insert: before + TABLE + after }], () => EditorSelection.range(start + 2, start + 10));
}

// active says which buttons look pressed for the cursor or selection.
export function active(state) {
  const { from, to } = state.selection.main;
  const tree = syntaxTree(state);
  const line = state.doc.lineAt(from).text;
  const out = { block: Boolean(within(tree, from, ["FencedCode"])) };
  for (const k of Object.keys(NODE)) out[k] = Boolean(around(tree, NODE[k], from, to));
  out.heading = out.block ? 0 : HEAD.exec(line)?.[1].length || 0;
  out.list = !out.block && Boolean(ITEM.exec(line)?.[2]);
  out.quote = !out.block && QUOTE.test(line);
  out.link = Boolean(around(tree, "Link", from, to));
  return out;
}
