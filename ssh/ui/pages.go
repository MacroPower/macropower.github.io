package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

// postReader shows a post. With pictured, half blocks draw its images.
func postReader(l *library, r *resource, pictured bool) *reader {
	return &reader{
		kind: readKind, title: title{kind: "post", scope: r.name, count: -1}, name: r.name, res: r,
		build: l.article(r.title, r.sub, r.post.Body, r.url, pictured),
	}
}

func cvReader(l *library, s *content.Site, now time.Time) *reader {
	r := cvResource(s)
	rd := &reader{
		kind: readKind, title: title{kind: "cv", scope: r.name, count: -1}, name: r.name, res: r,
		labels: map[string]string{},
		build: l.article(s.Name, []string{s.JobTitle, s.CV.Company.Name, s.CV.Company.Location, s.CV.Company.Dates},
			cvText(s, now), r.url, false),
	}

	for _, x := range roleResources(s, now) {
		rd.labels[x.section] = x.label
	}

	return rd
}

// cvText is the CV as markdown.
func cvText(s *content.Site, now time.Time) string {
	var b strings.Builder

	list := func(items []string) {
		for _, x := range items {
			fmt.Fprintf(&b, "- %s\n", x)
		}

		b.WriteString("\n")
	}

	fmt.Fprintf(&b, "## About\n\n%s\n\n## Roles\n\n", s.CV.About)

	for i, r := range roleResources(s, now) {
		x := &s.CV.Roles[i]
		fmt.Fprintf(&b, "### %s\n\n*%s to %s, %s*\n\n", x.Title, x.Start, x.End, span(duration(r, now)))
		list(x.Bullets)
	}

	e := s.CV.Education
	fmt.Fprintf(&b, "## Education\n\n### %s\n\n*%s, %s to %s*\n\n", e.Degree, e.School, e.Start, e.End)
	list(e.Bullets)
	b.WriteString("## Projects\n\n")

	for i := range s.CV.Projects {
		p := &s.CV.Projects[i]
		u := repoURL(p)
		fmt.Fprintf(&b, "### %s\n\n[%s](%s), %d stars\n\n", p.Name, address(u), u, p.Stars)
		list(p.Bullets)
	}

	return b.String()
}

// article renders a title, a line of facts, and the markdown of the web page at
// url. With pictured, each image shows above its link.
func (l *library) article(name string, facts []string, body, url string, pictured bool) func(int, int) page {
	render := func(k pageKey) page {
		lines := styled(sStrong, wrap(name, k.width))
		lines = append(lines, styled(sText, wrapParts(facts, k.width))...)
		lines = append(lines, "")

		o := markdown.Options{Width: k.width, Room: k.room, Palette: palette, WideDiagram: wideNote(k.url)}

		var shown []picture

		if k.pictures {
			o.Image = func(url string) []string {
				p, ok := newPicture(url, k.width)
				if !ok {
					return nil
				}

				shown = append(shown, p)

				return p.halfBlocks()
			}
		}

		d := markdown.Render(k.body, o)
		for i := range d.Headings {
			d.Headings[i].Line += len(lines)
		}

		for i := range shown {
			shown[i].line = d.Images[i] + len(lines)
		}

		p := newPage(append(lines, d.Lines...), d.Headings)
		p.pictures = shown

		return p
	}
	diagram := markdown.DiagramWidth(body)

	return func(w, room int) page {
		// More room than the widest diagram needs does not change the page.
		room = min(room, max(w, diagram))

		return l.page(pageKey{url: url, body: body, width: w, room: room, pictures: pictured}, render)
	}
}

// wideNote returns the text that replaces a diagram that is too wide for the
// window. It links to the web page at url.
func wideNote(url string) func(columns int) string {
	return func(columns int) string {
		note := "This diagram is too wide for this app."
		if w := windowFor(columns); w > 0 {
			note = fmt.Sprintf("This diagram needs a window that is %d columns wide.", w)
		}

		return fmt.Sprintf("%s You can also [see it on the website](%s).", note, url)
	}
}

func describeReader(r *resource) *reader {
	return &reader{
		kind: describeKind, title: title{kind: "describe", scope: r.path(), count: -1}, name: "describe", res: r,
		build: func(w, _ int) page { return newPage(r.describe(w), nil) },
	}
}

func yamlReader(r *resource) *reader {
	return &reader{
		kind: yamlKind, title: title{kind: "yaml", scope: r.path(), count: -1}, name: "yaml", res: r,
		build: func(w, _ int) page { return newPage(r.yaml(w), nil) },
	}
}
