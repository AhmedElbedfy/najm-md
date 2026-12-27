// Package diff compares two texts line by line, for "this file changed on
// disk" and for version history.
package diff

import "strings"

// Line is one row of a comparison.
type Line struct {
	Op   string `json:"op"` // "same", "del" (only in the old text), "add" (only in the new one) or "gap"
	Text string `json:"text"`
	Old  int    `json:"old,omitempty"` // 1-based line numbers; 0 when the line isn't there
	New  int    `json:"new,omitempty"`
}

// Result is a comparison with a few unchanged lines around each change.
type Result struct {
	Lines     []Line `json:"lines"`
	Added     int    `json:"added"`
	Removed   int    `json:"removed"`
	Truncated bool   `json:"truncated"` // more than MaxLines rows
}

// Limits keep a comparison of two very different large files quick.
const (
	Context  = 3
	MaxLines = 2000
	maxEdits = 1000 // above this, the middle is shown as replaced
	maxText  = 2000 // characters of one line
)

// Compare shows what changes old into new.
func Compare(old, new string) Result {
	a, b := split(old), split(new)
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	post := 0
	for post < len(a)-pre && post < len(b)-pre && a[len(a)-1-post] == b[len(b)-1-post] {
		post++
	}
	var rows []Line
	for i := 0; i < pre; i++ {
		rows = append(rows, Line{"same", a[i], i + 1, i + 1})
	}
	rows = append(rows, middle(a[pre:len(a)-post], b[pre:len(b)-post], pre)...)
	for i := post; i > 0; i-- {
		rows = append(rows, Line{"same", a[len(a)-i], len(a) - i + 1, len(b) - i + 1})
	}
	return trim(rows)
}

func split(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if s == "" {
		return nil
	}
	// The end of the last line is not a line of its own.
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

// middle is Myers' algorithm: the shortest list of deletions and additions.
func middle(a, b []string, off int) []Line {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	max := n + m
	if max > maxEdits {
		max = maxEdits
	}
	v := make([]int, 2*max+3)
	at := func(k int) int { return k + max + 1 }
	var trace [][]int
	found := false
	for d := 0; d <= max && !found; d++ {
		trace = append(trace, append([]int(nil), v[at(-d)-1:at(d)+2]...))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[at(k-1)] < v[at(k+1)]) {
				x = v[at(k+1)]
			} else {
				x = v[at(k-1)] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[at(k)] = x
			if x >= n && y >= m {
				found = true
				break
			}
		}
	}
	if !found {
		var rows []Line
		for i, s := range a {
			rows = append(rows, Line{"del", s, off + i + 1, 0})
		}
		for i, s := range b {
			rows = append(rows, Line{"add", s, 0, off + i + 1})
		}
		return rows
	}
	// Walk back from the end.
	var rev []Line
	x, y := n, m
	for d := len(trace) - 1; d >= 0; d-- {
		t := trace[d] // t[i] is v at diagonal i-d-1 before step d
		get := func(k int) int { return t[k+d+1] }
		k := x - y
		var pk int
		if k == -d || (k != d && get(k-1) < get(k+1)) {
			pk = k + 1
		} else {
			pk = k - 1
		}
		px := get(pk)
		py := px - pk
		if d == 0 {
			px, py = 0, 0
		}
		for x > px && y > py {
			rev = append(rev, Line{"same", a[x-1], off + x, off + y})
			x--
			y--
		}
		if d > 0 {
			if x == px {
				rev = append(rev, Line{"add", b[y-1], 0, off + y})
			} else {
				rev = append(rev, Line{"del", a[x-1], off + x, 0})
			}
		}
		x, y = px, py
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// trim keeps Context unchanged lines around each change.
func trim(rows []Line) Result {
	res := Result{Lines: []Line{}}
	keep := make([]bool, len(rows))
	for i, r := range rows {
		if r.Op == "same" {
			continue
		}
		if r.Op == "add" {
			res.Added++
		} else {
			res.Removed++
		}
		for j := i - Context; j <= i+Context; j++ {
			if j >= 0 && j < len(rows) {
				keep[j] = true
			}
		}
	}
	gap := false
	for i, r := range rows {
		if !keep[i] {
			gap = true
			continue
		}
		if gap {
			res.Lines = append(res.Lines, Line{Op: "gap"})
			gap = false
		}
		if len(res.Lines) >= MaxLines {
			res.Truncated = true
			return res
		}
		if rs := []rune(r.Text); len(rs) > maxText {
			r.Text = string(rs[:maxText]) + "…"
		}
		res.Lines = append(res.Lines, r)
	}
	if gap && len(res.Lines) > 0 {
		res.Lines = append(res.Lines, Line{Op: "gap"})
	}
	return res
}
