package markdown

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

const (
	// Drawing holds the characters that mark a line of a diagram.
	drawing = "│─┌└║╔╚"

	quoteBar = "│ "
	ellipsis = "\u2026"
)

var (
	listItem  = regexp.MustCompile(`^\s*([-*+]|\d+\.)\s`)
	bullet    = regexp.MustCompile(`^\s*(•|\d+\.) `)
	bareURL   = regexp.MustCompile(`(^|\s)(https?://[^\s<>]*[^\s<>.,;:!?)])`)
	linkDef   = regexp.MustCompile(`^\s*\[[^\]]+\]:`)
	comment   = regexp.MustCompile(`^\s*(#|//) ?`)
	tableRule = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
)

// tableStarts reports whether the first line is the header of a table.
func tableStarts(lines []string) bool {
	return len(lines) > 1 && strings.Contains(lines[0], "|") &&
		strings.Contains(lines[1], "|") && tableRule.MatchString(lines[1])
}

// split cuts markdown at its blank lines, and keeps a list whole. It returns
// the link definitions apart, because every block can refer to them.
func split(lines []string) ([][]string, string) {
	var (
		blocks [][]string
		b      []string
		defs   strings.Builder
	)

	fence, list := false, false
	for i, l := range lines {
		switch {
		case strings.HasPrefix(strings.TrimSpace(l), "```"):
			fence = !fence

		case fence:
		case linkDef.MatchString(l):
			defs.WriteString(l + "\n")

			continue

		case listItem.MatchString(l):
			list = true

		case strings.TrimSpace(l) == "":
			next := ""
			for _, n := range lines[i+1:] {
				next = n
				if strings.TrimSpace(n) != "" {
					break
				}
			}

			if list && (listItem.MatchString(next) || strings.HasPrefix(next, "  ")) {
				break
			}

			if len(b) > 0 {
				blocks = append(blocks, b)
			}

			b, list = nil, false

			continue
		}

		b = append(b, l)
	}

	if len(b) > 0 {
		blocks = append(blocks, b)
	}

	return blocks, defs.String()
}

// prepare puts each paragraph, quote, and list item on one source line, splits
// the code lines that do not fit, and replaces the diagrams that do not fit.
func prepare(src string, o Options) []string {
	const (
		block = iota // the next line starts anew
		text         // the next line can continue this one
		quote
		table // each line is a row
	)

	var out []string

	lines := strings.Split(src, "\n")
	fence, opened, state := false, 0, block // the last fence opened at line opened of out

	for i, l := range lines {
		t := strings.TrimSpace(l)

		switch {
		case strings.HasPrefix(t, "```"):
			if !fence {
				opened = len(out)
			}

			fence, state = !fence, block

			out = append(out, l)

			if n := diagramWidth(out[opened:]); !fence && n > o.Room && o.WideDiagram != nil {
				out = append(out[:opened], "", labelURLs(o.WideDiagram(n)), "")
			}

			continue

		case fence:
			out = append(out, splitCode(l, o.Width-4)...)

			continue

		case !linkDef.MatchString(l):
			l = labelURLs(l)
			t = strings.TrimSpace(l)
		}

		q, quoted := strings.CutPrefix(t, ">")
		q = strings.TrimSpace(q)

		switch {
		case state == table && t != "":
		case tableStarts(lines[i:]):
			state = table

			out = append(out, "") // a table has a block of its own

		case t == "", quoted && q == "", strings.HasPrefix(t, "#"), strings.HasPrefix(t, "|"), linkDef.MatchString(l):
			state = block

		case quoted && state == quote && !listItem.MatchString(q):
			out[len(out)-1] += " " + q

			continue

		case quoted:
			state = quote

		case state == text && !listItem.MatchString(l):
			out[len(out)-1] += " " + t

			continue

		default:
			state = text
		}

		out = append(out, l)
	}

	return out
}

// DiagramWidth returns the least [Options] Room that shows every diagram of src,
// or 0 when src has no diagram.
func DiagramWidth(src string) int {
	return diagramWidth(strings.Split(strings.ReplaceAll(src, "\t", "  "), "\n"))
}

// diagramWidth is the width of the drawing in a code block, or 0 for other
// code. Two columns of margin count too.
func diagramWidth(code []string) int {
	n := 0
	for _, l := range code {
		if strings.ContainsAny(l, drawing) {
			n = max(n, ansi.StringWidth(strings.TrimRight(l, " "))+2)
		}
	}

	return n
}

// labelURLs turns each bare URL into a link, so that each line of a URL that
// wraps still opens the whole of it. The label leaves out the scheme.
func labelURLs(l string) string {
	return bareURL.ReplaceAllStringFunc(l, func(m string) string {
		g := bareURL.FindStringSubmatch(m)
		label := strings.ReplaceAll(content.DisplayURL(g[2]), "_", `\_`)

		return g[1] + "[" + label + "](" + g[2] + ")"
	})
}

// splitCode breaks a line at spaces. A comment repeats its marker on each new
// line, and other code indents by four more columns.
func splitCode(l string, w int) []string {
	l = strings.ReplaceAll(l, "\t", "  ")
	if ansi.StringWidth(l) <= w || strings.ContainsAny(l, drawing) {
		return []string{l}
	}

	first := l[:len(l)-len(strings.TrimLeft(l, " "))]
	next := first + "    "

	if c := comment.FindString(l); c != "" {
		first, next = c, c
	}

	if w-ansi.StringWidth(next) < 20 {
		return []string{l}
	}

	var out []string

	line, fresh := first, true
	for f := range strings.SplitSeq(l[len(first):], " ") {
		if !fresh && ansi.StringWidth(line)+1+ansi.StringWidth(f) > w {
			out, line, fresh = append(out, line), next, true
		}

		if !fresh {
			line += " "
		}

		line, fresh = line+f, false
	}

	return append(out, line)
}

// plain is the text of a styled line without trailing spaces.
func plain(l string) string { return strings.TrimRight(ansi.Strip(l), " ") }

// trim removes trailing spaces from a styled line.
func trim(l string) string { return ansi.Truncate(l, ansi.StringWidth(plain(l)), "") }

// reflow wraps the lines of d to w columns, and cuts a diagram at room columns.
func reflow(d Doc, w, room int, p Palette) Doc {
	var out []string

	moved := make([]int, len(d.Lines))
	for i, l := range d.Lines {
		moved[i] = len(out)

		text := plain(l)
		if ansi.StringWidth(text) <= w {
			out = append(out, trim(l))

			continue
		}

		head, next, from := "", "", 0

		switch {
		case bullet.MatchString(text):
			from = ansi.StringWidth(bullet.FindString(text))
			head, next = ansi.Truncate(l, from, ""), strings.Repeat(" ", from)

		case strings.HasPrefix(text, quoteBar):
			from = 2
			head = lipgloss.NewStyle().Foreground(lipgloss.Color(p.Rule)).Render(quoteBar)
			next = head

		case strings.HasPrefix(text, "  ") && strings.ContainsAny(text, drawing):
			out = append(out, ansi.Truncate(trim(l), room, ellipsis))

			continue

		case strings.HasPrefix(text, "  "):
			// This line of code has no space to break at.
			for j, x := range strings.Split(ansi.Hardwrap(trim(l), w-4, true), "\n") {
				if j > 0 {
					x = "    " + x
				}

				out = append(out, x)
			}

			continue
		}

		body := trim(l)
		if from > 0 {
			body = ansi.TruncateLeft(body, from, "")
		}

		for x := range strings.SplitSeq(lipgloss.Wrap(body, w-from, ""), "\n") {
			out = append(out, head+x)
			head = next
		}
	}

	first, last := 0, len(out)
	for first < last && plain(out[first]) == "" {
		first++
	}

	for last > first && plain(out[last-1]) == "" {
		last--
	}

	for i := range d.Headings {
		d.Headings[i].Line = moved[d.Headings[i].Line] - first
	}

	d.Lines = out[first:last]

	return d
}
