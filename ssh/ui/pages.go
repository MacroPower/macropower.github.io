package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

func postReader(r *resource) *reader {
	return &reader{
		kind: readKind, title: title{kind: "post", scope: r.name, count: -1}, name: r.name, res: r,
		build: article(r.title, r.sub, r.post.Body, r.url),
	}
}

func cvReader(s *content.Site, now time.Time) *reader {
	r := cvResource(s)
	rd := &reader{
		kind: readKind, title: title{kind: "cv", scope: r.name, count: -1}, name: r.name, res: r,
		labels: map[string]string{},
		build: article(s.Name, []string{s.JobTitle, s.CV.Company.Name, s.CV.Company.Location, s.CV.Company.Dates},
			cvText(s, now), r.url),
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
// url.
func article(name string, facts []string, body, url string) func(int, int) page {
	wide := func(columns int) string {
		note := "This diagram is too wide for this app."
		if w := windowFor(columns); w > 0 {
			note = fmt.Sprintf("This diagram needs a window that is %d columns wide.", w)
		}

		return fmt.Sprintf("%s You can also [see it on the website](%s).", note, url)
	}

	return func(w, room int) page {
		var p page

		p.lines = append(p.lines, styled(sStrong, wrap(name, w))...)
		p.lines = append(p.lines, styled(sText, wrapParts(facts, w))...)
		p.lines = append(p.lines, "")

		d := markdown.Render(body, markdown.Options{Width: w, Room: room, Palette: palette, WideDiagram: wide})
		for _, h := range d.Headings {
			h.Line += len(p.lines)
			p.heads = append(p.heads, h)
		}

		p.lines = append(p.lines, d.Lines...)

		return p
	}
}

func describeReader(r *resource) *reader {
	return &reader{
		kind: describeKind, title: title{kind: "describe", scope: r.path(), count: -1}, name: "describe", res: r,
		build: func(w, _ int) page { return page{lines: r.describe(w)} },
	}
}

func yamlReader(r *resource) *reader {
	return &reader{
		kind: yamlKind, title: title{kind: "yaml", scope: r.path(), count: -1}, name: "yaml", res: r,
		build: func(w, _ int) page { return page{lines: r.yaml(w)} },
	}
}
