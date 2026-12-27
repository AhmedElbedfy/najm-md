// Words and cursor position for the status bar. The words are counted once
// when a file opens; after that only the text around a change is counted
// again, so typing in a large file stays fast.
import { StateField } from "@codemirror/state";

const SPACE = /\s/;
const LETTER = /[\p{L}\p{N}]/u;
const space = (c) => c === 32 || (c >= 9 && c <= 13) || (c >= 0x85 && SPACE.test(String.fromCharCode(c)));
const letter = (c) => (c < 128 ? (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || (c >= 48 && c <= 57) : LETTER.test(String.fromCodePoint(c)));

// A word is anything between spaces that holds a letter or a digit, in any
// script: "don't", "192.0.2.1" and "**bold**" are one word, "---" is none.
export function countWords(chunks) {
  let n = 0, inside = false; // inside a run whose letter was seen
  for (const s of typeof chunks === "string" ? [chunks] : chunks) {
    for (let i = 0; i < s.length; i++) {
      const c = s.charCodeAt(i);
      if (space(c)) inside = false;
      else if (!inside && letter(c >= 0xd800 && c < 0xdc00 ? s.codePointAt(i) : c)) { inside = true; n++; }
    }
  }
  return n;
}

// edge moves from pos to the nearest space before (dir -1) or after it.
function edge(doc, pos, dir) {
  for (let step = 64; ; step *= 4) {
    const s = dir < 0 ? doc.sliceString(Math.max(0, pos - step), pos) : doc.sliceString(pos, pos + step);
    if (dir < 0) { for (let i = s.length - 1; i >= 0; i--) if (space(s.charCodeAt(i))) return pos - s.length + i + 1; }
    else for (let i = 0; i < s.length; i++) if (space(s.charCodeAt(i))) return pos + i;
    if (s.length < step) return dir < 0 ? pos - s.length : pos + s.length;
    pos += dir * s.length;
  }
}

export const words = StateField.define({
  create: (state) => countWords(state.doc.iter()),
  update(n, tr) {
    if (!tr.docChanged) return n;
    const was = tr.startState.doc, now = tr.newDoc;
    const parts = [];
    tr.changes.iterChangedRanges((fromA, toA, fromB, toB) => {
      const p = [edge(was, fromA, -1), edge(was, toA, 1), edge(now, fromB, -1), edge(now, toB, 1)];
      const last = parts[parts.length - 1];
      if (last && p[0] <= last[1]) { last[1] = Math.max(last[1], p[1]); last[3] = Math.max(last[3], p[3]); } // two changes in one word
      else parts.push(p);
    });
    for (const [a, b, c, d] of parts) n += countWords(now.iterRange(c, d)) - countWords(was.iterRange(a, b));
    return n;
  },
});

// info is what the status bar shows about the cursor and the selection.
export function info(state) {
  const { main, ranges } = state.selection;
  const line = state.doc.lineAt(main.head);
  let column = 1;
  for (const _ of state.sliceDoc(line.from, main.head)) column++; // whole characters, not halves of an emoji
  let picked = 0, chars = 0;
  for (const r of ranges) if (!r.empty) {
    picked += r.from === 0 && r.to === state.doc.length ? state.field(words) : countWords(state.doc.iterRange(r.from, r.to));
    chars += r.to - r.from;
  }
  return { line: line.number, column, words: state.field(words), picked, chars };
}
