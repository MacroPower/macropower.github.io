package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// quoteBar starts each line of a quote.
const quoteBar = "│ "

// index is the text of a page for a search. It joins the lines of a paragraph,
// so that a search finds a phrase that wraps.
type index struct {
	text  string   // lower case
	lines []extent // the part of text that each line holds
	lead  []string // what each line has before that part
}

// extent is a part of a string, from start (inclusive) to end (exclusive).
type extent struct{ start, end int }

func newIndex(lines []string) index {
	var (
		x index
		b strings.Builder
	)

	quoted := false // whether the line before is part of a quote
	for i, l := range lines {
		full := strings.ToLower(plainText(l))
		text := strings.TrimLeft(full, " ")

		rest, quote := strings.CutPrefix(text, quoteBar)
		if quote && quoted {
			text = rest
		}

		quoted = quote

		switch {
		case i == 0:
		case text == "" || x.lines[i-1].start == b.Len():
			b.WriteByte('\n')
		case !strings.HasSuffix(b.String(), "-") || strings.HasSuffix(b.String(), " -"):
			b.WriteByte(' ')
		}

		x.lines = append(x.lines, extent{b.Len(), b.Len() + len(text)})
		x.lead = append(x.lead, strings.TrimSuffix(full, text))
		b.WriteString(text)
	}

	x.text = b.String()

	return x
}

// find returns the lines where a match of q starts, and the columns that the
// matches cover in each line.
func (x index) find(q string) ([]int, map[int][]lipgloss.Range) {
	q = strings.ToLower(q)
	if strings.TrimSpace(q) == "" {
		return nil, nil
	}

	var found []int

	marks := map[int][]lipgloss.Range{}
	line := 0

	for from := 0; ; {
		k := strings.Index(x.text[from:], q)
		if k < 0 {
			return found, marks
		}

		start, end := from+k, from+k+len(q)
		from = end

		for x.lines[line].end <= start && line < len(x.lines)-1 {
			line++
		}

		if n := len(found); n == 0 || found[n-1] != line {
			found = append(found, line)
		}

		for i := line; i < len(x.lines) && x.lines[i].start < end; i++ {
			l := x.lines[i]
			a, z := max(start, l.start), min(end, l.end)

			if a < z {
				at := width(x.lead[i] + x.text[l.start:a])
				marks[i] = append(marks[i], lipgloss.NewRange(at, at+width(x.text[a:z]), sMatch.Style))
			}
		}
	}
}
