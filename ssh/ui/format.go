package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// width counts the columns of s as [ansi.StringWidth] does. It reads ASCII and
// the escape codes of colors and links itself, because most of a screen is made of them.
func width(s string) int {
	n := 0

	for i := 0; i < len(s); {
		c := s[i]
		ascii := c >= ' ' && c <= '~'

		switch {
		case ascii && (i+1 == len(s) || s[i+1] < utf8.RuneSelf):
			n++
			i++

		// A longer character starts here or, after ASCII, at the next byte. It
		// can be a mark that joins the ASCII character.
		case ascii, c >= 0xc2 && c <= 0xf4:
			cluster, w := ansi.FirstGraphemeCluster(s[i:], ansi.GraphemeWidth)
			n, i = n+w, i+len(cluster)

		default:
			end := escapeEnd(s, i)
			if end < 0 {
				return n + ansi.StringWidth(s[i:])
			}

			i = end
		}
	}

	return n
}

// escapeEnd returns the end of the escape code for a color, a font style, or a
// link that starts at s[i], or -1 when something else does.
func escapeEnd(s string, i int) int {
	switch {
	case strings.HasPrefix(s[i:], "\x1b["):
		for i += 2; i < len(s); i++ {
			switch c := s[i]; {
			case c == 'm':
				return i + 1
			case c != ';' && (c < '0' || c > '9'):
				return -1
			}
		}

	case strings.HasPrefix(s[i:], "\x1b]8;"):
		for i += 4; i < len(s); i++ {
			switch c := s[i]; {
			case c == '\a':
				return i + 1
			case c < ' ' || c > '~':
				return -1
			}
		}
	}

	return -1
}

// plainText is the text of a styled line without trailing spaces.
func plainText(s string) string { return strings.TrimRight(ansi.Strip(s), " ") }

const ellipsis = "\u2026"

// cut shortens s to w columns. An ellipsis marks the cut.
func cut(s string, w int) string {
	if w <= 0 {
		return ""
	}

	if width(s) <= w {
		return s
	}

	return ansi.Truncate(s, w, ellipsis)
}

// fit joins as many names as fit in w columns, and counts the others.
func fit(names []string, w int) string {
	for n := len(names); n > 0; n-- {
		s := strings.Join(names[:n], ", ")
		if n < len(names) {
			s += fmt.Sprintf(", +%d", len(names)-n)
		}

		if width(s) <= w {
			return s
		}
	}

	return ""
}

// blanks is a run of n spaces, or nothing when n is negative.
func blanks(n int) string { return strings.Repeat(" ", max(0, n)) }

// pad cuts or fills s to exactly w columns.
func pad(s string, w int) string {
	n := width(s)
	if n > w {
		s = cut(s, w)
		n = width(s)
	}

	return s + blanks(w-n)
}

// wrap breaks s at spaces only, so that a hyphenated name remains whole.
func wrap(s string, w int) []string {
	w = max(w, 2) // the widest character, so that every pass makes progress

	var out []string

	line := ""
	for f := range strings.FieldsSeq(s) {
		for width(f) > w {
			if line != "" {
				out, line = append(out, line), ""
			}

			head := ansi.Truncate(f, w, "")
			out, f = append(out, head), f[len(head):]
		}

		switch {
		case line == "":
			line = f
		case width(line)+1+width(f) <= w:
			line += " " + f
		default:
			out, line = append(out, line), f
		}
	}

	if line != "" {
		out = append(out, line)
	}

	return out
}

// wrapParts joins parts with three spaces, and starts a line when the next
// part does not fit.
func wrapParts(parts []string, w int) []string {
	const sep = "   "

	var out []string

	line := ""
	for _, s := range parts {
		switch {
		case s == "":
		case line == "":
			line = s
		case width(line)+width(sep)+width(s) <= w:
			line += sep + s
		default:
			out, line = append(out, cut(line, w)), s
		}
	}

	if line != "" {
		out = append(out, cut(line, w))
	}

	return out
}

func styled(st style, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = st.Render(l)
	}

	return out
}

// age formats a duration the way kubectl does: days for two years, then years
// and days, then years alone.
func age(from, now time.Time) string {
	d := max(0, int(now.Sub(from).Hours()/24))
	switch y := d / 365; {
	case y < 2:
		return fmt.Sprintf("%dd", d)
	case y < 8 && d%365 > 0:
		return fmt.Sprintf("%dy%dd", y, d%365)
	default:
		return fmt.Sprintf("%dy", y)
	}
}

// months counts the calendar months from a through b, inclusive.
func months(a, b time.Time) int {
	return (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month()) + 1
}

func span(n int) string {
	switch {
	case n < 12:
		return fmt.Sprintf("%dmo", n)
	case n%12 == 0:
		return fmt.Sprintf("%dy", n/12)
	default:
		return fmt.Sprintf("%dy %dmo", n/12, n%12)
	}
}

// slug turns a title into the name of a resource.
func slug(s string) string {
	var b strings.Builder

	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}

			dash = false

			b.WriteRune(r)

		case r != '.':
			dash = true
		}
	}

	return b.String()
}
