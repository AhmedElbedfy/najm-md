// Package search finds words in the workspace. The index lives in memory
// only: nothing from a file is written to disk, and what the user searches
// for is never logged.
package search

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Limits.
const (
	MaxTotal = 200 << 20 // text held in memory; files beyond it are found by name only
	MaxHits  = 100
	maxLines = 3   // shown for one file
	maxShown = 160 // characters of one line
)

type entry struct {
	name   string // folded file name
	text   string
	folded string // same number of lines as text
}

// Index holds the text of the workspace.
type Index struct {
	mu    sync.RWMutex
	files map[string]entry
	total int
}

// New makes an empty index.
func New() *Index { return &Index{files: map[string]entry{}} }

// Set adds or replaces a file. name is what the user sees; text is "" for a
// locked file, which is found by name only.
func (x *Index) Set(id, name, text string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.drop(id)
	if x.total+len(text) > MaxTotal {
		text = ""
	}
	x.total += len(text)
	x.files[id] = entry{fold(name), text, fold(text)}
}

// Delete removes a file.
func (x *Index) Delete(id string) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.drop(id)
}

func (x *Index) drop(id string) {
	if e, ok := x.files[id]; ok {
		x.total -= len(e.text)
		delete(x.files, id)
	}
}

// Part is a piece of a shown line; Hit marks the words that matched.
type Part struct {
	Text string `json:"text"`
	Hit  bool   `json:"hit,omitempty"`
}

// Row is one matching line.
type Row struct {
	Line  int    `json:"line"`
	Parts []Part `json:"parts"`
}

// Hit is one file that holds every word of the query.
type Hit struct {
	ID    string `json:"id"`
	Rows  []Row  `json:"rows"`
	Count int    `json:"count"`
	score int
}

// Find returns the files that hold every word of q in their name or text.
// Case, Arabic vowel marks and the common spellings of alef, ya and ta
// marbuta make no difference. "Words in quotes" must follow each other.
func (x *Index) Find(q string) []Hit {
	words := split(fold(q))
	if len(words) == 0 {
		return []Hit{}
	}
	x.mu.RLock()
	defer x.mu.RUnlock()
	hits := []Hit{}
	for id, e := range x.files {
		h := Hit{ID: id, Rows: []Row{}}
		all := true
		for _, w := range words {
			n := strings.Count(e.folded, w)
			inName := strings.Contains(e.name, w)
			if n == 0 && !inName {
				all = false
				break
			}
			h.Count += n
			h.score += min(n, 20)
			if inName {
				h.score += 100
			}
		}
		if !all {
			continue
		}
		hits = append(hits, h)
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		return x.files[hits[i].ID].name < x.files[hits[j].ID].name
	})
	if len(hits) > MaxHits {
		hits = hits[:MaxHits]
	}
	for i := range hits {
		e := x.files[hits[i].ID]
		hits[i].Rows = rows(e, words)
	}
	return hits
}

// split cuts a folded query into words, keeping "quoted text" together.
func split(q string) []string {
	var out []string
	for i, part := range strings.Split(q, `"`) {
		if i%2 == 1 {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
			continue
		}
		out = append(out, strings.Fields(part)...)
	}
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

// rows picks the lines with the most different words, and marks a heading up.
func rows(e entry, words []string) []Row {
	type cand struct{ line, score int }
	var best []cand
	line, start := 1, 0
	for start <= len(e.folded) {
		end := strings.IndexByte(e.folded[start:], '\n')
		if end < 0 {
			end = len(e.folded)
		} else {
			end += start
		}
		l := e.folded[start:end]
		s := 0
		for _, w := range words {
			if strings.Contains(l, w) {
				s += 2
			}
		}
		if s > 0 {
			if strings.HasPrefix(l, "#") {
				s++
			}
			best = append(best, cand{line, s})
		}
		start = end + 1
		line++
	}
	sort.SliceStable(best, func(i, j int) bool { return best[i].score > best[j].score })
	if len(best) > maxLines {
		best = best[:maxLines]
	}
	sort.Slice(best, func(i, j int) bool { return best[i].line < best[j].line })
	out := []Row{}
	for _, c := range best {
		out = append(out, Row{c.line, mark(nthLine(e.text, c.line), words)})
	}
	return out
}

func nthLine(s string, n int) string {
	for ; n > 1; n-- {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			return ""
		}
		s = s[i+1:]
	}
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// mark splits one line into plain and matching parts, around the first match.
func mark(line string, words []string) []Part {
	rs := []rune(line)
	hit := make([]bool, len(rs))
	var fb strings.Builder
	var back []int // byte in the folded line -> rune in the line
	for i, r := range rs {
		n := fb.Len()
		foldRune(&fb, r)
		for ; n < fb.Len(); n++ {
			back = append(back, i)
		}
	}
	f := fb.String()
	first := -1
	for _, w := range words {
		for at := 0; ; {
			i := strings.Index(f[at:], w)
			if i < 0 {
				break
			}
			i += at
			from, to := back[i], back[i+len(w)-1]
			for j := from; j <= to; j++ {
				hit[j] = true
			}
			if first < 0 || from < first {
				first = from
			}
			at = i + len(w)
		}
	}
	lo := 0
	if first > maxShown/2 {
		lo = first - maxShown/4
	}
	hi := min(len(rs), lo+maxShown)
	parts := []Part{}
	if lo > 0 {
		parts = append(parts, Part{Text: "…"})
	}
	for i := lo; i < hi; {
		j := i
		for j < hi && hit[j] == hit[i] {
			j++
		}
		parts = append(parts, Part{string(rs[i:j]), hit[i]})
		i = j
	}
	if hi < len(rs) {
		parts = append(parts, Part{Text: "…"})
	}
	return parts
}

func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		foldRune(&b, r)
	}
	return b.String()
}

func foldRune(b *strings.Builder, r rune) {
	switch {
	case r < utf8.RuneSelf:
		if 'A' <= r && r <= 'Z' {
			r += 'a' - 'A'
		}
		b.WriteByte(byte(r))
		return
	case r >= 0x064B && r <= 0x0652, r == 0x0670, r == 0x0640: // vowel marks, tatweel
		return
	case r == 'أ' || r == 'إ' || r == 'آ' || r == 'ٱ':
		r = 'ا'
	case r == 'ى':
		r = 'ي'
	case r == 'ة':
		r = 'ه'
	default:
		r = unicode.ToLower(r)
	}
	b.WriteRune(r)
}
