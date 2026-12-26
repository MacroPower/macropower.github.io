package ui

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

const none = "<none>"

// cvKind is the kind of the resource that stands for the whole CV.
const cvKind = "CV"

// resource is one thing on the site: a post, a project, a CV entry, a link, or
// a sponsor. A pod or a Secret of the simulated [cluster] is one too. Tables, panels,
// describe, and YAML all show resources.
type resource struct {
	start    time.Time
	end      time.Time
	sections func() []markdown.Heading
	logs     func() []string // nil when r is not a pod
	other    *resource       // see [secretResource], nil when r is not a Secret
	project  *content.Project
	post     *content.Post
	url      string // empty for a pod and a Secret
	api      string // the API version, when it is not that of the site
	kind     string
	section  string
	label    string
	about    string
	title    string
	name     string
	notes    []string
	sub      []string
	fields   []field
	bad      bool // whether r is in trouble
	decoded  bool // whether r is a Secret that shows its values
}

// field is one entry of a resource. Describe and YAML both render from it.
type field struct {
	label string // describe label, empty when only YAML shows the field
	path  string // YAML section and key, such as spec.title, empty when only describe shows the field
	str   string
	list  []string
	items [][]field // each path starts at the item
	num   int
	kind  fieldKind
}

type fieldKind int

const (
	stringField fieldKind = iota
	numberField
	listField      // short items
	proseField     // one paragraph
	paragraphField // several paragraphs
	urlField
	textField  // one line or more, which can break inside a word
	itemsField // objects, only in YAML
)

func (r *resource) path() string { return strings.ToLower(r.kind) + "/" + r.name }

// kinds is the plural name of the kind, as in roles.
func (r *resource) kinds() string { return strings.ToLower(r.kind) + "s" }

// notesLabel is the name that describe gives the notes.
func (r *resource) notesLabel() string {
	i := slices.IndexFunc(r.fields, func(f field) bool { return f.kind == paragraphField })

	return r.fields[i].label
}

// simulated reports whether r is in the [cluster].
func (r *resource) simulated() bool { return r.kind == podKind || r.kind == secretKind }

// done reports whether r is a CV entry that has ended.
func (r *resource) done() bool { return !r.end.IsZero() }

// view names the entry of [views] that lists r, or "" when none does.
func (r *resource) view() string {
	switch {
	case r.simulated():
		return "" // no number key opens the pods or the Secrets
	case r.post != nil:
		return "posts"
	case r.project != nil:
		return "projects"
	case r.kind == "Link":
		return "links"
	case r.kind == "Sponsor":
		return "sponsors"
	default:
		return "cv"
	}
}

func orNone(s string) string {
	if s == "" {
		return none
	}

	return s
}

func minutes(p *content.Post) string { return fmt.Sprintf("%d min", p.Minutes()) }

func postResource(p *content.Post, now time.Time) *resource {
	return &resource{
		kind: "Post", name: p.Slug, title: p.Title, about: p.Description, url: p.URL, post: p,
		sections: sync.OnceValue(func() []markdown.Heading { return markdown.Outline(p.Body) }),
		sub:      []string{p.Date.Format("2 January 2006"), minutes(p) + " read", strings.Join(p.Categories, ", ")},
		fields: []field{
			{label: "Title", path: "spec.title", str: p.Title},
			{label: "Series", path: "metadata.labels.series", str: p.Series},
			{label: "Categories", path: "spec.categories", list: p.Categories, kind: listField},
			{label: "Published", str: p.Date.Format("Mon, 02 Jan 2006")},
			{path: "metadata.creationTimestamp", str: p.Date.Format(time.RFC3339)},
			{label: "Age", str: age(p.Date, now)},
			{label: "Words", path: "status.words", num: p.Words, kind: numberField},
			{label: "Reading time", str: minutes(p)},
			{path: "status.readingMinutes", num: p.Minutes(), kind: numberField},
			{label: "URL", path: "spec.url", str: p.URL, kind: urlField},
			{label: "Description", path: "spec.description", str: p.Description, kind: proseField},
		},
	}
}

func projectResources(s *content.Site, now time.Time) []*resource {
	out := make([]*resource, len(s.Projects))
	for i := range s.Projects {
		out[i] = projectResource(&s.Projects[i], s, now)
	}

	return out
}

func projectResource(p *content.Project, s *content.Site, now time.Time) *resource {
	r := &resource{
		kind: "Project", name: p.Name, title: p.Name, sub: p.Topics, about: p.Description, url: p.URL, project: p,
		fields: []field{
			{label: "Language", path: "spec.language", str: p.Language},
			{label: "Topics", path: "spec.topics", list: p.Topics, kind: listField},
			{label: "Stars", path: "status.stars", num: p.Stars, kind: numberField},
			{label: "Forks", path: "status.forks", num: p.Forks, kind: numberField},
			{label: "Updated", str: p.Updated + " (" + age(p.UpdatedAt(), now) + " ago)"},
			{path: "status.updated", str: p.Updated},
			{label: "Mentioned in", path: "status.mentionedIn", list: p.MentionedIn, kind: listField},
			{label: "URL", path: "spec.url", str: p.URL, kind: urlField},
			{label: "Description", path: "spec.description", str: p.Description, kind: proseField},
		},
	}

	for i := range s.CV.Projects {
		c := &s.CV.Projects[i]
		if strings.EqualFold(repoURL(c), p.URL) {
			r.fields = append(r.fields, field{
				label: "Notes from the CV", path: "spec.notes", list: c.Bullets, kind: paragraphField,
			})
		}
	}

	return r
}

// splitRole separates "Lead Software Engineer (Platform Engineering)" into the
// name of the role and its area.
func splitRole(t string) (string, string) {
	name, area, _ := strings.Cut(t, " (")

	return name, strings.TrimSuffix(area, ")")
}

func status(r *resource) string {
	if r.done() {
		return "Completed"
	}

	return "Running"
}

// duration is the time from the start of a CV entry to its end, or to now.
func duration(r *resource, now time.Time) int {
	if r.done() {
		now = r.end
	}

	return months(r.start, now)
}

// roleResources are the roles of the CV. A role keeps its area in its name only
// when another role has the same name.
func roleResources(s *content.Site, now time.Time) []*resource {
	short := func(x *content.Role) (string, string) {
		name, area := splitRole(x.Title)

		return strings.Replace(name, "Site Reliability Engineer", "SRE", 1), area
	}

	count := map[string]int{}
	for i := range s.CV.Roles {
		name, _ := short(&s.CV.Roles[i])
		count[name]++
	}

	var out []*resource

	for i := range s.CV.Roles {
		x := &s.CV.Roles[i]

		label, area := short(x)
		if count[label] > 1 && area != "" {
			label += ", " + area
		}

		out = append(out, roleResource(x, label, s, now))
	}

	return out
}

func roleResource(x *content.Role, label string, s *content.Site, now time.Time) *resource {
	_, area := splitRole(x.Title)
	r := &resource{
		kind:    "Role",
		name:    slug(label),
		title:   x.Title,
		notes:   x.Bullets,
		url:     cvURL(s),
		section: x.Title,
		label:   label,
		sub:     []string{s.CV.Company.Name, x.Start + " to " + x.End},
		start:   x.StartAt(),
		end:     x.EndAt(),
	}

	r.fields = []field{
		{label: "Title", path: "spec.title", str: x.Title},
		{label: "Area", path: "metadata.labels.area", str: area},
		{label: "Company", path: "spec.company", str: s.CV.Company.Name},
		{label: "Location", path: "spec.location", str: s.CV.Company.Location},
		{label: "Start", path: "status.startTime", str: x.Start},
	}
	r.fields = append(r.fields, endFields(r, x.End)...)
	r.fields = append(r.fields,
		field{label: "Duration", str: span(duration(r, now))},
		field{label: "Work", path: "spec.work", list: x.Bullets, kind: paragraphField},
	)

	return r
}

// endFields hold the end and the status of a CV entry. As in Kubernetes, the
// YAML of a job that is running has no completion time.
func endFields(r *resource, end string) []field {
	f := field{label: "End", str: end}
	if r.done() {
		f.path = "status.completionTime"
	}

	return []field{f, {label: "Status", path: "status.phase", str: status(r)}}
}

// cvResource stands for the whole CV. Its dates are those of the company.
func cvResource(s *content.Site) *resource {
	c := s.CV.Company
	from, to, _ := strings.Cut(c.Dates, " to ")
	r := &resource{
		kind: cvKind, name: slug(s.Name), title: s.Name, about: s.CV.About, url: cvURL(s),
		sub:   []string{s.JobTitle, c.Name, c.Dates},
		start: monthOf(from), end: monthOf(to),
	}

	r.fields = []field{
		{label: "Title", path: "spec.title", str: s.JobTitle},
		{label: "Company", path: "spec.company", str: c.Name},
		{label: "Location", path: "spec.location", str: c.Location},
		{label: "Start", path: "status.startTime", str: from},
	}
	r.fields = append(r.fields, endFields(r, to)...)
	r.fields = append(r.fields,
		field{label: "Roles", path: "status.roles", num: len(s.CV.Roles), kind: numberField},
		field{label: "URL", path: "spec.url", str: cvURL(s), kind: urlField},
		field{label: "About", path: "spec.about", str: s.CV.About, kind: proseField},
	)

	return r
}

func educationResource(s *content.Site) *resource {
	e := s.CV.Education
	r := &resource{
		kind: "Education", name: slug(e.Degree), title: e.Degree, notes: e.Bullets, url: cvURL(s),
		section: e.Degree, label: e.Degree,
		sub:   []string{e.School, e.Start + " to " + e.End},
		start: monthOf(e.Start), end: monthOf(e.End),
	}

	r.fields = []field{
		{label: "Degree", path: "spec.degree", str: e.Degree},
		{label: "School", path: "spec.school", str: e.School},
		{label: "Start", path: "status.startTime", str: e.Start},
	}
	r.fields = append(r.fields, endFields(r, e.End)...)
	r.fields = append(r.fields, field{label: "Notes", path: "spec.notes", list: e.Bullets, kind: paragraphField})

	return r
}

func cvProjectResource(p *content.CVProject) *resource {
	u := repoURL(p)

	return &resource{
		kind: "Project", name: slug(p.Name), title: p.Name, notes: p.Bullets, url: u, section: p.Name,
		sub: []string{fmt.Sprintf("%d stars", p.Stars)},
		fields: []field{
			{label: "Title", path: "spec.title", str: p.Name},
			{label: "Stars", path: "status.stars", num: p.Stars, kind: numberField},
			{label: "URL", path: "spec.url", str: u, kind: urlField},
			{label: "Notes", path: "spec.notes", list: p.Bullets, kind: paragraphField},
		},
	}
}

func linkResource(x content.Social) *resource {
	return &resource{
		kind: "Link", name: x.Name, title: x.Name, url: x.URL,
		fields: []field{
			{label: "Short name", path: "spec.shortName", str: x.Short},
			{label: "URL", path: "spec.url", str: x.URL, kind: urlField},
		},
	}
}

// linkResources are the email address and the social links.
func linkResources(s *content.Site) []*resource {
	out := []*resource{linkResource(content.Social{Name: "email", URL: mailto + s.Email})}
	for _, x := range s.Socials {
		out = append(out, linkResource(x))
	}

	return out
}

func sponsorResource(x *content.Sponsor) *resource {
	return &resource{
		kind: "Sponsor", name: slug(x.Name), title: x.Name, url: x.URL,
		fields: []field{
			{label: "Full name", path: "spec.fullName", str: x.Name},
			{label: "URL", path: "spec.url", str: x.URL, kind: urlField},
		},
	}
}

const mailto = "mailto:"

// address is u as a person reads it.
func address(u string) string { return content.DisplayURL(strings.TrimPrefix(u, mailto)) }

func cvURL(s *content.Site) string { return "https://" + s.Host + "/cv/" }

func repoURL(p *content.CVProject) string { return "https://github.com/" + p.Repo }

// monthOf reads a date such as "March 2025". Any other text, such as
// "Current", gives the zero time.
func monthOf(s string) time.Time {
	t, err := time.Parse("January 2006", s)
	if err != nil {
		return time.Time{}
	}

	return t
}

// technologies is the list that a bullet of a CV project gives.
func technologies(p *content.CVProject) []string {
	for _, b := range p.Bullets {
		if t, ok := strings.CutPrefix(b, "Technologies: "); ok {
			return strings.Split(t, ", ")
		}
	}

	return nil
}
