package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

// The commands that try to change the site. Each of them shows a dialog instead,
// because the sessions share the site and visitors must not change it. Only
// [deleteCommand] on a pod works, because each session has its own [cluster].
const (
	deleteCommand = "delete"
	editCommand   = "edit"
	scaleCommand  = "scale"
)

// The status of the second replica of the CV.
const (
	pending       = "Pending"
	pendingReason = "Insufficient coffee"
)

// attempt opens the dialog of a command that tries to change the resource that
// args name, or the selected one.
func (m *model) attempt(command, args string) tea.Cmd {
	m.leaveLists()

	r := m.top().resource()

	if name := target(args); name != "" {
		r = m.find(name)
		if r == nil {
			return m.complain("%q was not found", cut(name, 30))
		}
	}

	switch {
	case r == nil:
		return m.complain("Select a row to %s first.", command)
	case command == scaleCommand && r.kind == cvKind:
		m.scale()
	case command == deleteCommand:
		m.push(&dialog{
			title: title{kind: command, scope: r.path(), count: -1},
			text:  func(w int) []string { return styled(sText, wrap("Delete "+r.path()+"?", w)) },
			keys:  []hint{{show: "enter", what: "Delete", rank: 2}, {show: "esc", what: "Cancel", rank: 1}},
			confirm: func(m *model) tea.Cmd {
				m.pop()

				if r.kind == podKind {
					return m.deletePod(r)
				}

				m.push(m.refusal(command, r))

				return nil
			},
		})

	default:
		m.push(m.refusal(command, r))
	}

	return nil
}

// leaveLists closes the help, the aliases, and an earlier dialog. They do not
// show a resource, so a command is about the screen below them. The stack also
// never holds two dialogs.
func (m *model) leaveLists() {
	for len(m.stack) > 1 && !m.ofResources() {
		m.pop()
	}
}

// ofResources reports whether the top screen is about resources. A table of
// resources is, even when it shows no rows.
func (m *model) ofResources() bool {
	if t, ok := m.top().(*table); ok && t.ofResources() {
		return true
	}

	return m.top().view() != "" || m.top().resource() != nil
}

// target returns the name in args. It joins a kind and a name with a slash,
// and ignores options and numbers, as in "post nix-everything --replicas 2".
func target(args string) string {
	words := slices.DeleteFunc(strings.Fields(args), func(s string) bool {
		_, err := strconv.Atoi(s)

		return err == nil || strings.HasPrefix(s, "-")
	})

	return strings.Join(words, "/")
}

// find returns the resource with a name, or with a path such as
// role/lead-software-engineer or roles/lead-software-engineer. It returns nil
// when none has it.
func (m *model) find(name string) *resource {
	for _, view := range append(views[1:], podsView, secretsView) {
		for _, r := range m.table(view).rows {
			for _, s := range []string{r.res.name, r.res.path(), r.res.kinds() + "/" + r.res.name} {
				if strings.EqualFold(s, name) {
					return r.res
				}
			}
		}
	}

	return nil
}

func closeKeys() []hint { return []hint{{show: "esc", what: "Close", rank: 1}} }

// refusal shows the error of a command that tried to change r.
func (m *model) refusal(command string, r *resource) *dialog {
	msg := forbidden(m.userName(), command, r)

	return &dialog{
		title: title{kind: command, scope: r.path(), count: -1}, keys: closeKeys(),
		text: func(w int) []string { return styled(sError, wrap(msg, w)) },
	}
}

// forbidden is the error that kubectl prints when the user has no right to run
// a command on r.
func forbidden(user, command string, r *resource) string {
	verb, kinds := command, r.kinds()
	object := kinds

	// Kubectl edits and scales a resource with a patch.
	switch command {
	case editCommand:
		verb = "patch"
	case scaleCommand:
		verb, object = "patch", kinds+"/scale"
	}

	msg := fmt.Sprintf("Error from server (Forbidden): %s %q is forbidden: User %q cannot %s resource %q",
		kinds, r.name, user, verb, object)
	if r.simulated() {
		msg += fmt.Sprintf(" in the namespace %q", namespace)
	}

	return msg
}

// userName is the name of the visitor, as the header shows it.
func (m *model) userName() string {
	if width(m.visitor.User) == 0 {
		return "visitor"
	}

	return m.visitor.User
}

// scale adds a second replica of the CV to this session, and shows both
// replicas. A repeat does not add another one.
func (m *model) scale() {
	cv, second := cvResource(m.site), replicaResource(m.site)

	if !m.scaled {
		m.scaled = true

		for _, s := range m.stack {
			if t, ok := s.(*table); ok && t.kind == "cv" {
				t.addReplica(second)
			}
		}
	}

	m.push(&dialog{
		title: title{kind: scaleCommand, scope: cv.path(), count: -1}, keys: closeKeys(),
		text: func(w int) []string {
			name := width(second.name) + 3
			line := func(st style, a, b, c string) string {
				return cut(st.Render(pad(a, name)+pad(b, len(pending)+3)+c), w)
			}

			return append(
				styled(sText, wrap(cv.path()+" scaled", w)),
				"",
				line(sStrong, "NAME", "STATUS", "REASON"),
				line(sRow, cv.name, status(cv), none),
				line(sRow, second.name, pending, pendingReason),
			)
		},
	})
}

// addReplica adds the second replica below the first row, which is the CV.
func (t *table) addReplica(r *resource) {
	t.keepRow(func() {
		dash := cell{text: "-", void: true}
		t.add(r, word(r.path()), word(pendingReason), word(pending), dash, dash, dash)

		last := len(t.rows) - 1
		t.rows = slices.Insert(t.rows[:last], 1, t.rows[last])
	})
}

// replicaResource is the second replica of the CV, which never starts.
func replicaResource(s *content.Site) *resource {
	return &resource{
		kind: cvKind, name: slug(s.Name) + "-2", title: s.Name, url: cvURL(s),
		sub: []string{pending, pendingReason},
		fields: []field{
			{label: "Title", path: "spec.title", str: s.JobTitle},
			{label: "Status", path: "status.phase", str: pending},
			{label: "Reason", path: "status.reason", str: pendingReason},
			{label: "Message", path: "status.message", str: "0/1 nodes are available: 1 " + pendingReason + "."},
			{label: "URL", path: "spec.url", str: cvURL(s), kind: urlField},
		},
	}
}
