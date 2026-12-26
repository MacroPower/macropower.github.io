package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

// What enter does in some tables. The keys d and c do the same in every table.
const (
	copyVerb     = "Copy URL"
	describeVerb = "Describe"
)

// views are the screens behind the number keys, from 0.
var views = [...]string{"home", "posts", "projects", "cv", "links", "sponsors"}

// newTable returns the table of an entry of [views], or the events.
func newTable(view string, s *content.Site, now time.Time) *table {
	switch view {
	case "posts":
		return postsTable(s, now)
	case "projects":
		return projectsTable(s, now)
	case "cv":
		return cvTable(s, now)
	case "links":
		return linksTable(s)
	case "events":
		return eventsTable(s, now)
	default:
		return sponsorsTable(s)
	}
}

func postsTable(s *content.Site, now time.Time) *table {
	t := &table{
		kind: "posts", scope: "all", verb: "Read", noun: [2]string{"post", "posts"}, sortCol: 6,
		cols: []column{
			{title: "NAME", least: 34},
			{title: "TITLE", least: 40, drop: 4},
			{title: "SERIES", wide: 17, drop: 2},
			{title: "CATEGORIES", drop: 3},
			{title: "WORDS", right: true, drop: 1},
			{title: "READ", right: true, wide: 8, drop: 1},
			{title: "AGE", right: true, wide: 9, age: true},
		},
	}

	for i := range s.Posts {
		p := &s.Posts[i]
		read := cell{text: minutes(p), num: float64(p.Minutes())}
		t.add(
			postResource(p, now),
			word(p.Slug), word(p.Title), word(orNone(p.Series)), word(strings.Join(p.Categories, ", ")),
			number(p.Words), read, since(p.Date, now),
		)
	}

	return t
}

func projectsTable(s *content.Site, now time.Time) *table {
	t := &table{
		kind: "projects", scope: "all", verb: describeVerb, noun: [2]string{"project", "projects"},
		sortCol: 2, desc: true,
		cols: []column{
			{title: "NAME", least: 24},
			{title: "LANGUAGE", drop: 1},
			{title: "STARS", right: true},
			{title: "FORKS", right: true, drop: 2},
			{title: "UPDATED", right: true, drop: 1, age: true},
			{title: "DESCRIPTION", least: 28, drop: 3},
		},
	}

	for _, r := range projectResources(s, now) {
		p := r.project
		t.add(
			r,
			word(p.Name), word(orNone(p.Language)), number(p.Stars), number(p.Forks), since(p.UpdatedAt(), now),
			word(p.Description),
		)
	}

	return t
}

func cvTable(s *content.Site, now time.Time) *table {
	t := &table{
		kind: "cv", scope: "all", verb: "Read", noun: [2]string{"CV entry", "CV entries"}, sortCol: -1,
		cols: []column{
			{title: "NAME", least: 30},
			{title: "DETAIL", least: 24, drop: 1},
			{title: "STATUS"},
			{title: "STARTED", drop: 3, age: true},
			{title: "ENDED", drop: 3},
			{title: "DURATION", right: true},
		},
	}

	entry := func(r *resource, detail string) {
		n := duration(r, now)
		t.add(
			r, word(r.path()), word(orNone(detail)), word(status(r)),
			month(r.start), month(r.end), cell{text: span(n), num: float64(n)},
		)
	}

	entry(cvResource(s), s.CV.Company.Name)

	for _, r := range roleResources(s, now) {
		_, area := splitRole(r.title)
		entry(r, area)
	}

	entry(educationResource(s), s.CV.Education.School)

	for i := range s.CV.Projects {
		p := &s.CV.Projects[i]
		r, blank := cvProjectResource(p), cell{void: true}
		t.add(r, word(r.path()), word(fit(technologies(p), 32)), blank, blank, blank, blank)
	}

	return t
}

func linksTable(s *content.Site) *table {
	t := urlTable("links", "link")
	for _, r := range linkResources(s) {
		t.add(r, word(r.name), word(address(r.url)))
	}

	return t
}

func sponsorsTable(s *content.Site) *table {
	t := urlTable("sponsors", "sponsor")

	for i := range s.Sponsors {
		r := sponsorResource(&s.Sponsors[i])
		t.add(r, word(r.name), word(address(r.url)))
	}

	return t
}

func urlTable(kind, one string) *table {
	return &table{
		kind: kind, scope: "all", verb: copyVerb, noun: [2]string{one, kind}, sortCol: -1,
		cols: []column{{title: "NAME", wide: 20}, {title: "URL", least: 30, url: true}},
	}
}

// aliasesTable lists the commands that the command bar accepts.
func aliasesTable() *table {
	t := &table{
		kind: "aliases", scope: "all", verb: "Run", noun: [2]string{"command", "commands"}, sortCol: -1,
		cols: []column{{title: "NAME"}, {title: "KEY"}, {title: "ALIASES"}, {title: "OPENS", least: 16, drop: 1}},
		open: func(m *model, r record) tea.Cmd { return m.run(r.cells[0].text) },
	}

	for _, c := range commands {
		key := ""
		if c.key != "" {
			key = "<" + c.key + ">"
		}

		t.add(nil, word(c.names[0]), word(key), word(strings.Join(c.names[1:], ", ")), word(c.what))
	}

	return t
}
