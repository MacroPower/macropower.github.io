package ui

import "strings"

// binding is a key, or a command, and what it does.
type binding struct{ keys, what string }

type bindingGroup struct {
	name string
	keys []binding
}

var helpGroups = [...]bindingGroup{
	{"VIEWS", []binding{
		{"0 to 5", "Open a view"},
		{":", "Type a command"},
		{"ctrl-a", "List the commands"},
		{"esc", "Go back"},
		{"q", "Quit, also ctrl-c"},
	}},
	{"HOME", []binding{
		{"tab", "Next panel"},
		{"shift-tab", "Previous panel"},
		{"↑↓", "Move, also k and j"},
		{"enter", "Open the row"},
		{"/", "Filter the full table"},
	}},
	{"TABLES", []binding{
		{"↑↓", "Move, also k and j"},
		{"enter", "Open the row"},
		{"/", "Filter (!word hides)"},
		{"shift-n", "Sort by name"},
		{"shift-a", "Sort by age"},
		{"shift-letter", "Sort by other columns"},
		{"s", "Shell, in the pods"},
	}},
	{"ROWS AND TEXTS", []binding{
		{"d", "Describe it"},
		{"y", "Show it as YAML"},
		{"c", "Copy its URL"},
		{"x", "Decode a Secret"},
		{"ctrl-k", "Delete it"},
	}},
	{"TEXTS", []binding{
		{"↑↓", "Scroll one line"},
		{"space, b", "Page down, page up"},
		{"ctrl-d, ctrl-u", "Half a page down, up"},
		{"g, shift-g", "First line, last line"},
		{"tab", "Next section"},
		{"shift-tab", "Previous section"},
		{"s", "List the sections"},
		{"/", "Search"},
		{"n, shift-n", "Next, previous match"},
	}},
}

const helpIntro = "This site works like k9s, a terminal UI for Kubernetes clusters. " +
	"You can also use a mouse. Click a row to select it, and click it again to open it. " +
	"Most terminals open a link when you hold ctrl or cmd and click it. " +
	"To print a page instead, give ssh a command, such as cv or posts. The command help lists all of them."

// A column of help holds the keys and what they do. Two or more blank columns
// follow each of them.
const (
	helpKeys   = 16
	helpColumn = helpKeys + 23
)

func helpReader() *reader {
	return &reader{
		kind: helpKind, title: title{kind: "help", count: -1}, name: "help",
		build: func(w, room int) page { return newPage(helpLines(w, room), nil) },
	}
}

func helpLines(w, room int) []string {
	groups := append([]bindingGroup{}, helpGroups[:]...)
	cmds := bindingGroup{name: "COMMANDS"}

	for _, c := range commands {
		cmds.keys = append(cmds.keys, binding{":" + c.names[0], c.what})
	}

	groups = append(groups, cmds)

	// Each group joins the shortest column. The last one ends without blanks.
	cols := make([][]string, max(1, min(3, (room+2)/helpColumn)))
	for _, g := range groups {
		at := 0
		for i := range cols {
			if len(cols[i]) < len(cols[at]) {
				at = i
			}
		}

		cols[at] = append(cols[at], "", sStrong.Render(g.name))
		for _, k := range g.keys {
			cols[at] = append(cols[at], sKey.Render(pad(k.keys, helpKeys))+sText.Render(k.what))
		}
	}

	out := styled(sText, wrap(helpIntro, w))

	for i := 0; ; i++ {
		var l strings.Builder

		more := false
		for _, c := range cols {
			s := ""
			if i < len(c) {
				s, more = c[i], true
			}

			l.WriteString(pad(s, helpColumn))
		}

		if !more {
			return out
		}

		out = append(out, strings.TrimRight(l.String(), " "))
	}
}
