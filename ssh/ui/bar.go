package ui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// maxInput is the longest text that a bar takes.
const maxInput = 80

// command is a name that the command bar accepts.
type command struct {
	key   string // the key that also runs it, or "" when it has none
	what  string
	names []string // the others are aliases of the first
}

var commands = []command{
	{names: []string{"home"}, key: "0", what: "The dashboard"},
	{names: []string{"posts", "po", "post", "blog"}, key: "1", what: "Blog posts"},
	{names: []string{"projects", "proj", "pj", "project", "repos"}, key: "2", what: "GitHub projects"},
	{names: []string{"cv", "roles", "ro", "role", "resume", "about"}, key: "3", what: "Roles and education"},
	{names: []string{"links", "li", "link", "socials", "email"}, key: "4", what: "Email and profiles"},
	{names: []string{"sponsors", "sp", "sponsor"}, key: "5", what: "GitHub sponsors"},
	{names: []string{"events", "ev", "event", "timeline"}, what: "Timeline of the site"},
	{names: []string{podsView, "pod"}, what: "Pods of kube-system"},
	{names: []string{secretsView, "secret", "sec"}, what: "kube-system Secrets"},
	{names: []string{deleteCommand, "kill"}, key: "ctrl-k", what: "Delete the selection"},
	{names: []string{editCommand}, what: "Edit the selection"},
	{names: []string{scaleCommand}, what: "Scale the selection"},
	{names: []string{"aliases", "alias"}, key: "ctrl-a", what: "This list of commands"},
	{names: []string{"help", "h"}, key: "?", what: "The keys"},
	{names: []string{helmCommand}, what: "Upgrade a release"},
	{names: []string{"quit", "q", "q!", "exit"}, key: "q", what: "End the session"},
}

// complete returns the first name that starts with s. When s is itself a name,
// the result names the same command. Otherwise the aliases count after the
// names of the commands.
func complete(s string) string {
	s = strings.ToLower(s)
	if s == "" {
		return ""
	}

	for _, c := range commands {
		if slices.Contains(c.names, s) {
			i := slices.IndexFunc(c.names, func(n string) bool { return strings.HasPrefix(n, s) })

			return c.names[i]
		}
	}

	for _, c := range commands {
		if strings.HasPrefix(c.names[0], s) {
			return c.names[0]
		}
	}

	for _, c := range commands {
		for _, n := range c.names {
			if strings.HasPrefix(n, s) {
				return n
			}
		}
	}

	return ""
}

// resolve returns the command that s names or starts, or "".
func resolve(s string) string {
	full := complete(s)
	for _, c := range commands {
		if slices.Contains(c.names, full) {
			return c.names[0]
		}
	}

	return ""
}

// bar is the row that you type a command or a filter in.
type bar struct {
	target searcher // what a filter applies to
	input  string
}

func (m *model) openBar(sign byte) {
	b := &bar{}

	if sign == '/' {
		s, ok := m.top().(searcher)
		if !ok {
			return
		}

		s.begin()

		b.target, b.input = s, s.query()
	}

	m.bar, m.flash = b, ""
}

// set changes the text. A filter applies as you type it.
func (b *bar) set(v string) {
	if r := []rune(v); len(r) > maxInput {
		v = string(r[:maxInput])
	}

	b.input = v
	if b.target != nil {
		b.target.search(v)
	}
}

func (m *model) barKey(k, typed string) tea.Cmd {
	b := m.bar

	switch k {
	case "enter":
		m.bar = nil
		if b.target == nil {
			return m.run(b.input)
		}

	case "esc":
		b.set("")

		m.bar = nil

	case "ctrl+a":
		m.bar = nil

		return m.key(k)

	case "up", "down":
		if t, ok := b.target.(*table); ok {
			t.key(m, k)
		}

	case "tab", "right":
		if c := complete(b.input); b.target == nil && c != "" {
			b.input = c
		}

	case "backspace":
		if b.input == "" {
			m.bar = nil

			return nil
		}

		r := []rune(b.input)
		b.set(string(r[:len(r)-1]))

	case "ctrl+u":
		b.set("")

	case "ctrl+w":
		b.set(b.input[:strings.LastIndex(" "+strings.TrimRight(b.input, " "), " ")])

	default:
		// No command starts with a digit, so the number keys still work.
		if v := viewOf(k); v != "" && b.target == nil && b.input == "" {
			m.bar = nil

			return m.open(v)
		}

		if t := strings.Map(visitor.Printable, typed); t != "" {
			b.set(b.input + t)
		}
	}

	return nil
}

// run executes a command. Text after the name of a table filters it, as in
// "posts nix". Text after a command such as delete names a resource,
// and text after helm holds its arguments.
func (m *model) run(input string) tea.Cmd {
	name, rest, _ := strings.Cut(strings.TrimSpace(input), " ")
	if name == "" {
		return nil
	}

	if strings.EqualFold(name, encoreName) {
		return m.playEncore()
	}

	switch c := resolve(name); c {
	case "":
		return m.complain("%s is not a command. Press ctrl-a for the list.", cut(name, 12))
	case "quit":
		return tea.Quit
	case "help":
		m.reach(openHelp)
	case "aliases":
		m.reach(openAliases)
	case deleteCommand, editCommand, scaleCommand:
		return m.attempt(c, rest)
	case helmCommand:
		return m.helm(rest)
	default:
		return m.openFiltered(c, strings.TrimPrefix(strings.TrimSpace(rest), "/"))
	}

	return nil
}

// draw returns the framed row and the cursor, for a bar that starts at row y.
func (b *bar) draw(w, y int) ([]string, *tea.Cursor) {
	sign, ghost := "/", ""
	if b.target == nil {
		sign = ">"
		if c := complete(b.input); c != "" {
			ghost = c[len(strings.ToLower(b.input)):]
		}
	}

	// A long text shows its end.
	room := w - 7
	in := ansi.TruncateLeft(b.input, width(b.input)-room, "")

	r := &row{}
	r.put(1, sPrompt, sign)
	r.put(3, sStrong, in)
	r.put(3+width(in), sGhost, ghost)

	cursor := tea.NewCursor(4+width(in), y+1)
	cursor.Color = lipgloss.Color(text)

	return frame{w: w, h: 3, focused: true}.draw([]string{r.render(w-2, false)}), cursor
}
