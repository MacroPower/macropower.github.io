package ui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

const shellName = "shell"

// The limits of a [shell], because a visitor chooses what it holds.
const (
	shellInput    = 200 // characters of the input
	shellWords    = 200 // the words of a line, after the wildcards expand
	shellHistory  = 50  // commands to recall
	shellOutLines = 600 // the output of one command
	shellOutBytes = 32 << 10
	shellLines    = 1000 // the scrollback
	shellBytes    = 64 << 10
)

// shell is a screen with a simulated shell in the pod of etcd. Its commands are
// functions of this package, and its files exist only as [node] values. So it
// never starts a process, and it cannot reach the files of the server.
type shell struct {
	site *content.Site
	kube *cluster
	cwd  *node

	pod     string // the name of the pod
	input   string
	draft   string      // the new input, while an earlier command replaces it
	history []string    // the earlier commands, with the last one at the end
	rows    []string    // lines at the width of the window
	lines   []shellLine // the scrollback

	size   int // the bytes in lines
	recall int // the index in history of the input, or its length for a new input
	up     int // how many rows the visitor scrolled up from the end
	w, h   int

	curX, curY int // the cursor in the window, from the last draw

	stale  bool // whether rows does not show lines
	hidden bool // whether the cursor is below the rows that show
	done   bool // whether the shell ended
}

// shellLine is one line of the scrollback. A narrow window breaks its text.
type shellLine struct {
	lead string // styled, before the text
	text string
	bad  bool
}

func newShell(c *cluster, site *content.Site) *shell {
	s := &shell{site: site, kube: c, pod: c.pods[etcd].name, cwd: shellFiles(c, site)}
	s.cwd, _ = s.cwd.walk(etcdData)
	s.print("Type help for the commands, and exit to go back to the pods.", false)

	return s
}

// openShell opens a shell in the pod that r shows, or the error of kubectl when
// the pod has none.
func (m *model) openShell(r *resource) {
	msg := noShell(m.kube, m.kube.find(r.name))
	if msg == "" {
		m.push(newShell(m.kube, m.site))

		return
	}

	m.push(&dialog{
		title: title{kind: shellName, scope: r.path(), count: -1}, keys: closeKeys(),
		text: func(w int) []string { return styled(sError, wrap(msg, w)) },
	})
}

// noShell returns the error of kubectl exec for the pod of a, or "" when the pod
// has a shell. Only the image of etcd holds one.
func noShell(c *cluster, a app) string {
	switch p := c.pods[a]; {
	case p.was == pending:
		return "Error from server (BadRequest): pod " + p.name + " does not have a host assigned"
	case p.status != running:
		return fmt.Sprintf("error: unable to upgrade connection: container not found (%q)", a)
	case a != etcd:
		return "error: Internal error occurred: error executing command in container: " +
			`unable to start container process: exec: "sh": executable file not found in $PATH`

	default:
		return ""
	}
}

func (s *shell) crumb() string { return shellName }

func (s *shell) view() string { return "" }

func (s *shell) resource() *resource { return nil }

func (s *shell) hints() []hint {
	hs := []hint{{show: "enter", what: "Run", rank: 2}, {show: "ctrl-d", key: "ctrl+d", what: "Exit", rank: 1}}
	if s.input != "" {
		hs = append(hs, hint{show: "tab", what: "Complete", rank: 3})
	}

	if len(s.history) > 0 {
		hs = append(hs, hint{show: "↑↓", key: "up", what: "History", rank: 4})
	}

	return hs
}

func (s *shell) layout(w, h, _ int) {
	if w != s.w || s.stale {
		s.w, s.stale = w, false
		s.rows = s.rows[:0]

		for _, l := range s.lines {
			s.rows = append(s.rows, l.wrap(s.textWidth())...)
		}
	}

	s.h = h
	s.scroll(0)
}

// textWidth leaves a blank column between the frame and the text.
func (s *shell) textWidth() int { return s.w - 4 }

// shown is how many rows of text show.
func (s *shell) shown() int { return max(1, s.h-2) }

// scroll moves by rows, toward the end of the text when by is positive.
func (s *shell) scroll(by int) {
	last := len(s.rows) + len(s.prompt().wrap(s.textWidth())) - s.shown()
	s.up = max(0, min(s.up-by, last))
}

func (s *shell) wheel(_ *model, _, _, by int) { s.scroll(3 * by) }

// wrap breaks the line at column w, as a terminal does.
func (l shellLine) wrap(w int) []string {
	st := sText
	if l.bad {
		st = sError
	}

	// The path in a prompt can be longer than a row.
	var above []string

	for width(l.lead) > w {
		above = append(above, ansi.Cut(l.lead, 0, w))
		l.lead = ansi.Cut(l.lead, w, width(l.lead))
	}

	lead := width(l.lead)
	out := strings.Split(ansi.Hardwrap(blanks(lead)+l.text, w, true), "\n")
	out[0] = strings.TrimPrefix(out[0], blanks(lead))

	for i := range out {
		out[i] = st.Render(out[i])
	}

	out[0] = l.lead + out[0]

	return append(above, out...)
}

// prompt is the line that the visitor types in.
func (s *shell) prompt() shellLine {
	return shellLine{lead: sPrompt.Render(s.cwd.path()+" #") + " ", text: s.input}
}

// print adds text to the scrollback, without the characters that can change the
// terminal. It cuts text that is longer than the output of a command can be. An
// error follows when it cuts the text, or when cut says that a pipe did.
func (s *shell) print(text string, cut bool) {
	if text == "" {
		return
	}

	short := text[:min(len(text), shellOutBytes)]
	lines := strings.SplitN(strings.TrimSuffix(short, "\n"), "\n", shellOutLines+1)
	cut = cut || len(short) < len(text) || len(lines) > shellOutLines

	for _, l := range lines[:min(len(lines), shellOutLines)] {
		l = strings.ReplaceAll(strings.ToValidUTF8(l, string(utf8.RuneError)), "\t", blanks(4))
		s.add(shellLine{text: strings.Map(visitor.Printable, l)})
	}

	if cut {
		s.failf("sh: the output is too long, so the rest is missing")
	}
}

// failf prints an error of a command.
func (s *shell) failf(format string, a ...any) {
	s.add(shellLine{text: strings.Map(visitor.Printable, fmt.Sprintf(format, a...)), bad: true})
}

// add adds a line at the end, and drops the first ones when the scrollback is
// full.
func (s *shell) add(l shellLine) {
	s.lines, s.stale = append(s.lines, l), true
	s.size += len(l.lead) + len(l.text)

	n := 0
	for len(s.lines)-n > shellLines || s.size > shellBytes {
		s.size -= len(s.lines[n].lead) + len(s.lines[n].text)
		n++
	}

	s.lines = slices.Delete(s.lines, 0, n)
}

// key handles the key of a hint.
func (s *shell) key(m *model, k string) (tea.Cmd, bool) {
	s.press(m, k, "")

	return nil, true
}

// press handles every key, because each one can be a part of a command. So
// neither q nor ctrl-c quits the app here.
func (s *shell) press(m *model, k, typed string) {
	switch k {
	case "pgup":
		s.scroll(-max(1, s.shown()-2))

		return

	case "pgdown":
		s.scroll(max(1, s.shown()-2))

		return
	}

	s.up = 0

	switch k {
	case "ctrl+d":
		s.done = true
	case "esc":
		s.done = s.input == ""
		s.set("")

	case "enter":
		s.enter()
	case "ctrl+c":
		l := s.prompt()
		l.text += "^C"
		s.add(l)
		s.set("")

	case "ctrl+l":
		s.clear()
	case "ctrl+u":
		s.set("")
	case "ctrl+w":
		s.set(s.input[:strings.LastIndex(" "+strings.TrimRight(s.input, " "), " ")])
	case "backspace":
		_, n := utf8.DecodeLastRuneInString(s.input)
		s.set(s.input[:len(s.input)-n])

	case "tab":
		s.complete()
	case "up":
		s.remember(-1)
	case "down":
		s.remember(1)
	default:
		if t := strings.Map(visitor.Printable, typed); t != "" {
			s.set(s.input + t)
		}
	}

	if s.done {
		m.pop()
	}
}

// paste adds text to the input. It does not run the lines of the text.
func (s *shell) paste(text string) {
	text = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ", "\t", " ").Replace(strings.TrimRight(text, "\r\n"))
	s.up = 0
	s.set(s.input + strings.Map(visitor.Printable, text))
}

func (s *shell) set(input string) {
	if r := []rune(input); len(r) > shellInput {
		input = string(r[:shellInput])
	}

	s.input, s.recall = input, len(s.history)
}

func (s *shell) clear() { s.lines, s.size, s.stale = nil, 0, true }

// enter runs the input.
func (s *shell) enter() {
	line := s.input
	s.add(s.prompt())

	if n := len(s.history); strings.TrimSpace(line) != "" && (n == 0 || s.history[n-1] != line) {
		s.history = append(s.history, line)
		s.history = slices.Delete(s.history, 0, max(0, len(s.history)-shellHistory))
	}

	s.set("")
	s.run(line)
}

// remember replaces the input with an earlier command, or with a later one. The
// new input comes after the last command.
func (s *shell) remember(by int) {
	at := max(0, min(s.recall+by, len(s.history)))
	if at == s.recall {
		return
	}

	if s.recall == len(s.history) {
		s.draft = s.input
	}

	s.set(append(slices.Clone(s.history), s.draft)[at])

	s.recall = at
}

func (s *shell) draw(m *model, y int) []string {
	const inset = 1

	input := s.prompt().wrap(s.textWidth())
	n := len(s.rows) + len(input)
	from := max(0, n-s.shown()-s.up)
	lines := make([]string, 0, s.shown())

	for i := from; i < min(n, from+s.shown()); i++ {
		row := input[max(0, i-len(s.rows))]
		if i < len(s.rows) {
			row = s.rows[i]
		}

		lines = append(lines, blanks(inset)+row)
	}

	s.curX, s.curY = 1+inset+width(input[len(input)-1]), y+1+n-1-from
	s.hidden = n-1-from >= s.shown()

	f := frame{
		title: &title{kind: shellName, scope: "pod/" + s.pod, count: -1},
		w:     s.w, h: s.h, focused: m.focused(s),
	}
	if s.up > 0 {
		f.note = position(from, s.shown(), n)
	}

	return f.draw(lines)
}

// cursor is where the next character appears, or nil when that row does not
// show.
func (s *shell) cursor() *tea.Cursor {
	if s.hidden {
		return nil
	}

	c := tea.NewCursor(s.curX, s.curY)
	c.Color = lipgloss.Color(text)

	return c
}
