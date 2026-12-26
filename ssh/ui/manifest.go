package ui

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// describe renders the resource in the layout of kubectl describe.
func (r *resource) describe(w int) []string {
	labels := 0
	for _, f := range r.fields {
		if f.kind != proseField && f.kind != paragraphField {
			labels = max(labels, len(f.label)+3)
		}
	}

	var out []string

	put := func(label string, vals []string) {
		for i, v := range vals {
			l := ""
			if i == 0 {
				l = label + ":"
			}

			out = append(out, sField.Render(pad(l, labels))+v)
		}
	}
	room := w - labels

	put("Name", styled(sStrong, wrap(r.name, room)))
	put("Kind", []string{sText.Render(r.kind)})

	for _, f := range r.fields {
		if f.label == "" {
			continue
		}

		switch f.kind {
		case stringField:
			st := sText
			if f.str == "Running" {
				st = sBar
			}

			put(f.label, styled(st, wrap(orNone(f.str), room)))

		case numberField:
			put(f.label, []string{sText.Render(strconv.Itoa(f.num))})

		case urlField:
			put(f.label, styled(sLink.link(f.str), wrap(f.str, room)))

		case listField:
			put(f.label, styled(sText, wrap(orNone(strings.Join(f.list, ", ")), room)))

		case proseField:
			out = append(out, sField.Render(f.label+":"))
			for _, l := range wrap(f.str, w-2) {
				out = append(out, "  "+sText.Render(l))
			}

		case textField:
			if !strings.Contains(f.str, "\n") {
				put(f.label, styled(sText, broken(f.str, room)))

				continue
			}

			out = append(out, sField.Render(f.label+":"))
			for _, l := range broken(f.str, w-2) {
				out = append(out, "  "+sText.Render(l))
			}

		case paragraphField:
			out = append(out, sField.Render(f.label+":"))
			for _, l := range bullets(f.list, w-2) {
				out = append(out, "  "+l)
			}

		case itemsField:
		}
	}

	return out
}

// broken returns the lines of s. Lines that are wider than w break anywhere,
// because base64 has no spaces.
func broken(s string, w int) []string { return strings.Split(ansi.Hardwrap(s, w, true), "\n") }

// bullets renders each item as a paragraph behind a dash.
func bullets(items []string, w int) []string {
	var out []string

	for _, it := range items {
		mark := "- "
		for _, l := range wrap(it, w-2) {
			out = append(out, sText.Render(mark+l))
			mark = "  "
		}
	}

	return out
}

// yamlScalar quotes s when YAML can read it as something else than its text.
func yamlScalar(s string) string {
	if s == "" {
		return `""`
	}

	plain := !strings.ContainsAny(s[:1], "-?:,[]{}#&*!|>'\"%@` 0123456789~+.") &&
		!strings.Contains(s, ": ") && !strings.Contains(s, " #") && !strings.HasSuffix(s, ":")

	switch strings.ToLower(s) {
	case "true", "false", "null", "yes", "no", "on", "off":
		plain = false
	}

	if plain {
		return s
	}

	return strconv.Quote(s)
}

// yamlWriter collects the lines of a manifest that is at most w columns wide.
type yamlWriter struct {
	lines []string
	w     int
}

// yaml renders the resource as the manifest of a Kubernetes object.
func (r *resource) yaml(w int) []string {
	y := &yamlWriter{w: w}
	y.scalar(yamlKey(0, "apiVersion"), 1, cmp.Or(r.api, "jacobcolvin.com/v1"))
	y.scalar(yamlKey(0, "kind"), 1, r.kind)

	y.lines = append(y.lines, yamlKey(0, "metadata"))
	y.scalar(yamlKey(1, "name"), 2, r.name)
	y.section(1, "metadata.", r.fields)

	for _, f := range r.fields {
		if f.path != "" && !strings.Contains(f.path, ".") {
			y.field(0, f.path, f)
		}
	}

	for _, s := range []string{"data", "spec", "status"} {
		y.nested(0, "", s, r.fields)
	}

	return y.lines
}

func yamlKey(indent int, k string) string {
	return blanks(2*indent) + sField.Render(k) + sText.Render(":")
}

// section writes the fields whose path starts with prefix.
func (y *yamlWriter) section(indent int, prefix string, fs []field) {
	done := map[string]bool{}
	for _, f := range fs {
		rest, ok := strings.CutPrefix(f.path, prefix)
		if !ok {
			continue
		}

		k, _, nested := strings.Cut(rest, ".")

		switch {
		case !nested:
			y.field(indent, k, f)
		case !done[k]:
			done[k] = true
			y.nested(indent, prefix, k, fs)
		}
	}
}

// nested writes the section k below prefix, or nothing when it is empty.
func (y *yamlWriter) nested(indent int, prefix, k string, fs []field) {
	n := len(y.lines)
	y.lines = append(y.lines, yamlKey(indent, k))
	y.section(indent+1, prefix+k+".", fs)

	if len(y.lines) == n+1 {
		y.lines = y.lines[:n]
	}
}

func (y *yamlWriter) field(indent int, k string, f field) {
	switch f.kind {
	case numberField:
		y.lines = append(y.lines, yamlKey(indent, k)+" "+sNumber.Render(strconv.Itoa(f.num)))

	case listField, paragraphField:
		if len(f.list) == 0 {
			return
		}

		y.lines = append(y.lines, yamlKey(indent, k))
		for _, it := range f.list {
			y.scalar(blanks(2*indent)+sText.Render("-"), indent+1, it)
		}

	case itemsField:
		y.lines = append(y.lines, yamlKey(indent, k))
		for _, it := range f.items {
			n := len(y.lines)
			y.section(indent+1, "", it)

			// The dash takes the place of the indent of the first line.
			first := strings.TrimPrefix(y.lines[n], blanks(2*indent+2))
			y.lines[n] = blanks(2*indent) + sText.Render("- ") + first
		}

	case textField:
		y.text(yamlKey(indent, k), indent+1, f.str)
	case stringField, proseField, urlField:
		if f.str != "" {
			y.scalar(yamlKey(indent, k), indent+1, f.str)
		}
	}
}

// text writes s after head, or as a literal block with its own indent when it
// has more than one line or does not fit on the line. Kubernetes ignores the
// line breaks in a base64 value.
func (y *yamlWriter) text(head string, indent int, s string) {
	if q := yamlScalar(s); !strings.Contains(s, "\n") && width(head)+1+width(q) <= y.w {
		y.lines = append(y.lines, head+" "+sBar.Render(q))

		return
	}

	y.lines = append(y.lines, head+sText.Render(" |-"))
	for _, l := range broken(s, max(20, y.w-2*indent)) {
		y.lines = append(y.lines, blanks(2*indent)+sBar.Render(l))
	}
}

// scalar writes s after head, or as a folded block with its own indent when it
// does not fit on the line.
func (y *yamlWriter) scalar(head string, indent int, s string) {
	q := yamlScalar(s)
	if width(head)+1+width(q) > y.w && strings.Contains(s, " ") {
		y.lines = append(y.lines, head+sText.Render(" >-"))
		for _, l := range wrap(s, max(20, y.w-2*indent)) {
			y.lines = append(y.lines, blanks(2*indent)+sBar.Render(l))
		}

		return
	}

	st := sBar
	if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, mailto) {
		st = sLink.link(s)
	}

	y.lines = append(y.lines, head+" "+st.Render(q))
}
