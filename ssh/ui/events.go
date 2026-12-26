package ui

import (
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

// eventsTable merges the dated content of the site into one timeline, in the
// layout of kubectl get events. A project has only the date of its last update,
// so it gives one event. A CV entry gives one event for its start, and one for
// its end when it has ended.
func eventsTable(s *content.Site, now time.Time) *table {
	t := &table{
		kind: "events", scope: "all", verb: "Open", noun: [2]string{"event", "events"},
		cols: []column{
			{title: "AGE", age: true},
			{title: "TYPE", drop: 1},
			{title: "REASON"},
			{title: "OBJECT", least: 30},
			{title: "MESSAGE", least: 20, drop: 1},
		},
	}

	event := func(at time.Time, reason string, r *resource, message string) {
		t.add(r, since(at, now), word("Normal"), word(reason), word(r.path()), word(message))
	}
	// The end comes first, because the table keeps this order for events with
	// the same date.
	entry := func(r *resource, started, ended string) {
		if r.done() {
			event(r.end, ended, r, r.title)
		}

		event(r.start, started, r, r.title)
	}

	for i := range s.Posts {
		event(s.Posts[i].Date, "Published", postResource(&s.Posts[i], now), s.Posts[i].Title)
	}

	for _, r := range projectResources(s, now) {
		event(r.project.UpdatedAt(), "Updated", r, r.about)
	}

	roles := roleResources(s, now)
	for i, r := range roles {
		entry(r, startReason(roles[i:]), "Completed")
	}

	entry(educationResource(s), "Enrolled", "Graduated")

	return t
}

// startReason says how the first of the roles began. The roles before it
// follow, newest first.
func startReason(roles []*resource) string {
	if len(roles) == 1 {
		return "Hired"
	}

	name, _ := splitRole(roles[0].title)
	if before, _ := splitRole(roles[1].title); name == before {
		return "Transferred" // the same role in another area
	}

	return "Promoted"
}
