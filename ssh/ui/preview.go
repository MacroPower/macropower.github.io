package ui

import (
	"fmt"
	"strings"

	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

// previewHeight counts the lines of a preview of r, or returns 0 for a resource
// with a list that can fill any height.
func previewHeight(r *resource, w int) int {
	if r.post != nil || len(r.notes) > 0 {
		return 0
	}

	return len(preview(r, w, 50))
}

// preview describes a resource in at most h lines. The title, the facts, the
// text, and the URL come first. The sections of a post or the notes of a CV
// entry follow when they fit. The URL always shows in two lines or more. A pod
// has no URL, and its notes are its events.
func preview(r *resource, w, h int) []string {
	read := min(w, measure)

	out := styled(sStrong, wrap(r.title, read))
	out = out[:min(len(out), max(1, h-1))]

	facts := wrapParts(r.sub, read)
	if r.project != nil {
		facts = []string{fit(r.sub, read)} // topics
	}

	about := wrap(r.about, read)
	left := h - len(out)

	if r.url != "" {
		left-- // the last line is for the URL
	}

	if len(facts) > 0 && facts[0] != "" && left > 0 {
		out, left = append(out, sText.Render(facts[0])), left-1
	}

	if k := min(len(about), left); k > 0 {
		if k < len(about) {
			about[k-1] = continued(about[k-1], read)
		}

		out, left = append(out, styled(sRow, about[:k])...), left-k
	}

	if h > 1 && r.url != "" {
		u := strings.TrimPrefix(r.url, mailto)
		out = append(out, sLink.link(r.url).Render(cut(u, w)))
	}

	var (
		head  string
		items [][]string
	)

	switch {
	case r.post != nil:
		head = "SECTIONS"

		for _, x := range r.sections() {
			items = append(items, []string{sText.Render(indented(x))})
		}

	case len(r.notes) > 0:
		head = strings.ToUpper(r.notesLabel())
		for _, n := range r.notes {
			items = append(items, bullets([]string{n}, read))
		}
	}

	if list := firstOf(items, left-2); len(list) > 0 {
		out = append(out, "", sStrong.Render(head))
		out = append(out, list...)
	}

	for i := range out {
		out[i] = " " + out[i]
	}

	return out
}

// continued ends s with an ellipsis, which says that the text continues.
func continued(s string, w int) string {
	return strings.TrimRight(cut(s+" ", w-1), " ,;:."+ellipsis) + ellipsis
}

// indented is the text of a heading behind the indent of its level.
func indented(h markdown.Heading) string { return blanks(2*(h.Level-2)) + h.Text }

// firstOf returns the lines of the items that fit in h lines. The last line
// counts the items that do not fit.
func firstOf(items [][]string, h int) []string {
	total := 0
	for _, it := range items {
		total += len(it)
	}

	if total <= h {
		var out []string

		for _, it := range items {
			out = append(out, it...)
		}

		return out
	}

	var out []string

	for i, it := range items {
		if len(out)+len(it) > h-1 {
			if i == 0 {
				return nil
			}

			return append(out, sText.Render(fmt.Sprintf("and %d more", len(items)-i)))
		}

		out = append(out, it...)
	}

	return out
}
