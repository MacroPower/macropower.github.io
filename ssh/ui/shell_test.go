package ui

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

// etcdShell opens the shell of etcd.
var etcdShell = []string{":pods", "enter", "down", "down", "s"}

func startShell(t *testing.T, w, h int) *model {
	t.Helper()

	m := start(t, w, h)
	press(m, etcdShell...)
	topAs[*shell](t, m)

	return m
}

// output runs a line in the shell and returns what it prints.
func output(t *testing.T, m *model, line string) string {
	t.Helper()
	press(m, "ctrl+l", "ctrl+u")
	m.Update(tea.PasteMsg{Content: line})
	press(m, "enter")

	var out []string

	for i, l := range topAs[*shell](t, m).lines {
		if i > 0 {
			out = append(out, ansi.Strip(l.lead)+l.text)
		}
	}

	return strings.Join(out, "\n")
}

func TestShellOpens(t *testing.T) {
	t.Parallel()

	const (
		noExec      = `exec: "sh": executable file not found in $PATH`
		noContainer = "container not found"
	)

	tcs := map[string]struct {
		app   app
		setup func(m *model)
		want  string // the error, or empty for a shell
	}{
		"etcd":      {app: etcd},
		"coredns":   {app: coredns, want: noExec},
		"scheduler": {app: scheduler, want: noExec},
		"crashing":  {app: coffeeOperator, want: noContainer},
		"pending":   {app: jacob, want: "does not have a host assigned"},
		"deleted":   {app: etcd, setup: func(m *model) { m.kube.remove(etcd) }, want: noContainer},
		"starting": {
			app: etcd, setup: func(m *model) {
				m.kube.remove(etcd)
				advance(m)
			}, want: noContainer,
		},
		"after the upgrade": {
			app: jacob, setup: func(m *model) {
				m.kube.upgrade("1")
				settle(t, m)
			}, want: noExec,
		},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			if tc.setup != nil {
				tc.setup(m)
			}

			selectPod(m, tc.app)
			press(m, "s")
			fits(t, m, "shell")
			assert.Equal(t, []string{"home", "pods", "shell"}, crumbs(m))

			if tc.want == "" {
				topAs[*shell](t, m)

				return
			}

			assert.Contains(t, dialogText(t, m), tc.want)
			press(m, "esc")
			assert.Equal(t, []string{"home", "pods"}, crumbs(m))
		})
	}

	// Only the pods have the key.
	m := start(t, 80, 24)
	press(m, "1", "s")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m))
	press(m, ":pods zzzz", "enter", "s")
	assert.Equal(t, []string{"home", "pods"}, crumbs(m))
	press(m, ":secrets", "enter", "s")
	assert.Equal(t, []string{"home", "secrets"}, crumbs(m))
}

func TestShellExits(t *testing.T) {
	t.Parallel()

	for name, keys := range map[string][]string{
		"exit": {"exit", "enter"}, "ctrl-d": {"ctrl+d"}, "ctrl-d with input": {"ls", "ctrl+d"},
		"esc": {"esc"}, "esc with input": {"ls", "esc", "esc"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := startShell(t, 80, 24)
			press(m, keys...)
			assert.Equal(t, []string{"home", "pods"}, crumbs(m))
			assert.Equal(t, m.kube.pods[etcd].name, m.top().resource().name)
			assert.Nil(t, m.View().Cursor)
			assert.True(t, quits(press(m, "ctrl+c")))
		})
	}
}

// The keys of the app are text in the shell.
func TestShellTakesEveryKey(t *testing.T) {
	t.Parallel()

	m := startShell(t, 80, 24)

	const text = "echo q0?:/1"

	assert.False(t, quits(press(m, text)))
	assert.Nil(t, m.bar)
	assert.Equal(t, text, topAs[*shell](t, m).input)
	press(m, "enter")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "│ q0?:/1 ")

	press(m, "echo no")
	assert.False(t, quits(press(m, "ctrl+c")), "ctrl-c drops the line")
	assert.Empty(t, topAs[*shell](t, m).input)
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "# echo no^C")

	resize(m, 40, 10)
	assert.True(t, quits(press(m, "ctrl+c")), "a window that is too small shows no shell")
}

// Every path leads to a simulated file, so nothing of the machine that runs the
// server shows.
func TestShellReachesOnlySimulatedFiles(t *testing.T) {
	t.Parallel()

	here, err := filepath.Abs("shell_test.go")
	require.NoError(t, err)

	m := startShell(t, 80, 24)
	passwd := output(t, m, "cat /etc/passwd")
	assert.Regexp(t, `^root:x:0:0:root:/root:/bin/sh\ncoffee:.*\njacob:.*Needs coffee.*$`, passwd)

	for _, path := range []string{
		"../../../etc/passwd", "../../../../../../../../etc/passwd", "/../../etc/passwd", "//etc//passwd",
		"/etc/./passwd", "/root/../etc/passwd", "~/../etc/passwd",
	} {
		assert.Equal(t, passwd, output(t, m, "cat "+path), path)
	}

	for path, want := range map[string]string{
		"/": "/", "/..": "/", "../../": "/var", "../../..": "/", "../../../../../../../..": "/", "/etc/../..": "/",
	} {
		list := "etc/\nroot/\nvar/"
		if want == "/var" {
			list = "lib/"
		}

		assert.Equal(t, list, output(t, m, "ls "+path), path)
		assert.Empty(t, output(t, m, "cd "+path))
		assert.Equal(t, want, output(t, m, "pwd"), path)
		press(m, "cd /var/lib/etcd", "enter")
	}

	for _, path := range []string{
		here, "../.." + here, "shell_test.go", "../../hugo.toml", "/etc/shadow", "/proc/self/environ", "/tmp",
		"/proc", "/home", "/etc/nothing/../passwd",
	} {
		assert.Equal(t, "ls: "+path+": No such file or directory", output(t, m, "ls "+path))
		assert.Equal(t, "cat: can't open '"+path+"': No such file or directory", output(t, m, "cat "+path))
		assert.Contains(t, output(t, m, "cd "+path), "can't cd to")
	}

	press(m, "cd ../../../../..", "enter")
	assert.Equal(t, "/", output(t, m, "pwd"))

	assert.Equal(t, strings.Join([]string{
		"ETCD_DATA_DIR=/var/lib/etcd",
		"HOME=/root",
		"HOSTNAME=" + m.kube.pods[etcd].name,
		"KUBERNETES_SERVICE_HOST=10.96.0.1",
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"PWD=/",
		"SHELL=/bin/sh",
	}, "\n"), output(t, m, "env"))
}

// The app has no code that starts a process, opens a connection, or reads the
// files of the machine.
func TestAppImports(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.go")
	require.NoError(t, err)

	// The template packages read files by name.
	denied := `^(os|net|syscall|plugin|unsafe|io/ioutil|path/filepath|(html|text)/template|golang.org/x/sys)(/|$)`

	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}

		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		require.NoError(t, err)

		for _, i := range f.Imports {
			path, err := strconv.Unquote(i.Path.Value)
			require.NoError(t, err)
			assert.NotRegexp(t, denied, path, name)
		}
	}
}

func TestShellCommands(t *testing.T) {
	t.Parallel()

	const syntax = "sh: syntax error: "

	for line, want := range map[string]string{
		"":                    "",
		"   ":                 "",
		"pwd":                 "/var/lib/etcd",
		"whoami":              "root",
		"ls":                  "posts/\nsecrets/",
		"ls /root":            "todo.txt",
		"ls -a ~":             ".ash_history\ntodo.txt",
		"ls -l /etc/hostname": "-r--r--r-- root root     22 /etc/hostname",
		"ls secrets/promises ../etcd/secrets/admin-credentials": "secrets/promises:\ngiveYouUp\nletYouDown\nrunAroundAndDesertYou\n../etcd/secrets/admin-credentials:\npassword\nusername",
		"ls -z":                               "ls: unrecognized option: z",
		"ls /etc/passwd/":                     "ls: /etc/passwd/: Not a directory",
		"cat posts":                           "cat: read error: Is a directory",
		"cat ''":                              "cat: can't open '': No such file or directory",
		"cat":                                 "",
		"cat -z":                              "cat: unrecognized option: z",
		"echo hi | cat -":                     "hi",
		"cd /etc/passwd":                      "sh: cd: can't cd to /etc/passwd: Not a directory",
		"cat secrets/promises/giveYouUp | rm": "",
		"cat secrets/promises/letYouDown | base64 -d":                   "never",
		"base64 -d secrets/admin-credentials/password":                  "hunter2",
		"echo H4sIAAAAAAAC/8vIBACsKpPYAgAAAA== | base64 -d | gunzip -c": "hi",
		"echo H4sIAAAAAAAC/8vIBAAAAAAAAgAAAA== | base64 -d | gunzip":    "gunzip: corrupted data\nhi",
		"gunzip /etc/hostname":                                          "gunzip: invalid magic",
		"gunzip nope":                                                   "gunzip: can't open 'nope': No such file or directory",
		"gunzip -z":                                                     "gunzip: unrecognized option: z",
		"gunzip":                                                        "",
		"echo a  b | base64":                                            "YSBiCg==",
		"echo YSBiCg== | base64 -d":                                     "a b",
		"echo ??? | base64 -d":                                          "base64: invalid input",
		"base64 -z":                                                     "base64: unrecognized option: z",
		"echo GxtbMzFtG10wO3gHaGkK | base64 -d":                         "[31m]0;xhi",
		"echo":                                                          "",
		`echo "a  b" 'c "d"' \$HOME e\ f`:                               `a  b c "d" $HOME e f`,
		`echo $HOME ${HOME}x "$HOME" '$HOME'`:                           "/root /rootx /root $HOME",
		`echo "C:\dir" "\$HOME" "\\"`:                                   `C:\dir $HOME \`,
		"echo $NOPE $ 5$ ~ ~/x ~x x~":                                   "$ 5$ /root /root/x ~x x~",
		"vim":                                                           "sh: vim: not found",
		"vim | echo a":                                                  "sh: vim: not found\na",
		"rm -rf /":                                                      "rm: can't remove '/': Read-only file system",
		"rm -z":                                                         "rm: unrecognized option: z",
		"rm nope":                                                       "rm: can't remove 'nope': No such file or directory",
		"echo hi > /etc/passwd":                                         "sh: can't create /etc/passwd: Read-only file system",
		"echo hi >":                                                     syntax + "unexpected newline",
		"echo 'a":                                                       syntax + "unterminated quoted string",
		"ls | | cat":                                                    syntax + `unexpected "|"`,
		"ls |":                                                          syntax + "unexpected end of file",
		"ls; pwd":                                                       syntax + `unexpected ";"`,
		"echo $(ls)":                                                    syntax + `unexpected "("`,
	} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, output(t, startShell(t, 80, 24), line))
		})
	}

	// Each command of the list works.
	m := startShell(t, 160, 45)
	help := output(t, m, "help")

	for _, c := range shellCommands() {
		assert.Contains(t, help, c.name)

		if c.name != "exit" { // which closes the shell
			assert.NotContains(t, output(t, m, "echo x | "+c.name), "not found")
		}
	}

	facts := output(t, m, "neofetch")
	assert.Contains(t, facts, "root@"+m.kube.pods[etcd].name)
	assert.Regexp(t, `Coffee +none`, facts)
	assert.Contains(t, facts, m.site.Name)

	assert.Empty(t, output(t, m, "cd"))
	assert.Equal(t, "/root", output(t, m, "pwd"))

	m.kube.upgrade("1")
	settle(t, m)
	assert.Regexp(t, `Coffee +enough`, output(t, m, "neofetch"))
}

// The files hold the posts.
func TestShellFiles(t *testing.T) {
	t.Parallel()

	m := startShell(t, 120, 36)
	list := strings.Split(output(t, m, "ls posts"), "\n")
	assert.Len(t, list, len(m.site.Posts))

	for i := range m.site.Posts {
		p := &m.site.Posts[i]
		assert.Contains(t, list, p.Slug+".md")

		text := output(t, m, "cat posts/"+p.Slug+".md")
		assert.True(t, strings.HasPrefix(text, "# "+p.Title+"\n\n"), p.Slug)
		assert.Greater(t, len(text), len(p.Body)/2)
	}
}

// The shell and the list of Secrets show the same values, before an upgrade and
// after it.
func TestShellHoldsTheSecrets(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	same := func() {
		t.Helper()

		want := map[string]map[string]string{}
		for _, r := range secretsTable(m.kube).rows {
			want[r.res.name] = copySecret(t, m, r.res.name).Data
		}

		press(m, etcdShell...)

		got := map[string]map[string]string{}

		for dir := range strings.SplitSeq(output(t, m, "ls secrets"), "\n") {
			name := strings.TrimSuffix(dir, "/")
			got[name] = map[string]string{}

			for key := range strings.SplitSeq(output(t, m, "ls secrets/"+dir), "\n") {
				got[name][key] = output(t, m, "cat secrets/"+dir+key)
			}
		}

		assert.Equal(t, want, got)
	}

	same()

	// The clue in the history works.
	history := output(t, m, "cat ~/.ash_history")
	clue := regexp.MustCompile(`(?m)^cat .*$`).FindString(history)
	assert.Contains(t, output(t, m, clue), `"config":{"beans":0}`)

	press(m, "ctrl+d", ":helm upgrade coffee-operator --set beans=7", "enter")
	same()
	assert.Equal(t, history, output(t, m, "cat ~/.ash_history"))
	assert.Contains(t, output(t, m, clue), "No such file or directory", "an upgrade replaces the release")
	assert.Contains(t, output(t, m, strings.Replace(clue, ".v1/", ".v2/", 1)), `"config":{"beans":7}`)
}

// A short input can hold a very long text.
func TestShellLimitsGunzip(t *testing.T) {
	t.Parallel()

	var zipped bytes.Buffer

	w := gzip.NewWriter(&zipped)
	_, err := w.Write(make([]byte, 10<<20))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	require.Less(t, zipped.Len(), shellOutBytes)

	s := topAs[*shell](t, startShell(t, 80, 24))
	assert.Len(t, runGunzip(s, nil, zipped.String()), shellOutBytes+1)
}

func TestShellLimits(t *testing.T) {
	t.Parallel()

	m := startShell(t, 80, 24)
	s := topAs[*shell](t, m)

	m.Update(tea.PasteMsg{Content: "ls\n\x1b[31m" + strings.Repeat("x", 5000)})
	assert.Len(t, s.input, shellInput)
	assert.True(t, strings.HasPrefix(s.input, "ls [31mxx"), "a paste runs no command")
	press(m, "yy")
	assert.Len(t, s.input, shellInput)
	press(m, "enter")

	m.Update(tea.PasteMsg{Content: "echo a"})
	m.Update(tea.PasteMsg{Content: "  b\r\nls\n"})
	assert.Equal(t, "echo a  b ls", s.input)
	press(m, "ctrl+u")

	const post = "posts/nix-everything.md"

	out := output(t, m, "cat "+post+" "+post+" "+post)
	assert.LessOrEqual(t, strings.Count(out, "\n"), shellOutLines)
	assert.LessOrEqual(t, len(out), shellOutBytes+100)
	assert.True(t, strings.HasSuffix(out, "the rest is missing"))

	// A pipe also cuts the text, which the last command can make shorter.
	for _, line := range []string{
		"cat " + post + " " + post + " | base64 | base64 -d",
		"cat " + post + " " + post + " " + post + " | cat",
	} {
		out = output(t, m, line)
		assert.Equal(t, 1, strings.Count(out, "the rest is missing"), line)
		assert.True(t, strings.HasSuffix(out, "the rest is missing"), line)
	}

	assert.NotContains(t, output(t, m, "cat secrets/promises/giveYouUp | base64 | base64 -d"), "missing")

	s.print(strings.Repeat("a", shellOutBytes+1), false)
	assert.True(t, s.lines[len(s.lines)-1].bad)

	for i := range 100 {
		press(m, fmt.Sprint("cat posts/nix-everything.md ", i), "enter")

		size := 0
		for _, l := range s.lines {
			size += len(l.lead) + len(l.text)
		}

		require.Equal(t, size, s.size)
		require.LessOrEqual(t, size, shellBytes)
		require.LessOrEqual(t, len(s.lines), shellLines)
		require.LessOrEqual(t, len(s.history), shellHistory)
	}

	assert.Equal(t, "cat posts/nix-everything.md 99", s.history[len(s.history)-1])

	for range shellLines + 10 {
		press(m, "enter")
	}

	assert.Len(t, s.lines, shellLines)
}

func TestShellEditing(t *testing.T) {
	t.Parallel()

	m := startShell(t, 80, 24)
	s := topAs[*shell](t, m)

	for _, step := range []struct {
		keys []string
		want string
	}{
		{[]string{"echo one", "backspace"}, "echo on"},
		{[]string{"ctrl+w"}, "echo "},
		{[]string{"ctrl+u"}, ""},
		{[]string{"backspace"}, ""},
		{[]string{"up"}, ""},
		{[]string{"ls po", "up"}, "ls po"},
		{[]string{"down"}, "ls po"},
		{[]string{"ctrl+u", "echo 1", "enter", "echo 2", "enter", "echo 2", "enter", "up"}, "echo 2"},
		{[]string{"up"}, "echo 1"},
		{[]string{"up"}, "echo 1"},
		{[]string{"down"}, "echo 2"},
		{[]string{"down"}, ""},
		{[]string{"down"}, ""},
		{[]string{"ls po", "down"}, "ls po"},
		{[]string{"up"}, "echo 2"},
		{[]string{"left"}, "echo 2"},
		{[]string{"up"}, "echo 1"},
		{[]string{"down", "down"}, "ls po"},
		{[]string{"ctrl+u"}, ""},
		{[]string{"wh", "tab"}, "whoami "},
		{[]string{"| b", "tab"}, "whoami | base64 "},
		{[]string{"ctrl+u", "cat se", "tab"}, "cat secrets/"},
		{[]string{"et", "tab", "tab"}, "cat secrets/etcd-encryption-key/key "},
		{[]string{"~/t", "tab"}, "cat secrets/etcd-encryption-key/key ~/todo.txt "},
		{[]string{"/etc/h", "tab"}, "cat secrets/etcd-encryption-key/key ~/todo.txt /etc/hostname "},
		{[]string{"ctrl+u", "ls ../../l", "tab"}, "ls ../../lib/"},
		{[]string{"ctrl+u", "ls /nope/x", "tab"}, "ls /nope/x"},
		{[]string{"ctrl+u", "ls zz", "tab"}, "ls zz"},
	} {
		press(m, step.keys...)
		assert.Equal(t, step.want, s.input, "%v", step.keys)
	}

	press(m, "ctrl+u", "ctrl+l", "c", "tab")
	assert.Equal(t, "c", s.input)
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "│ cat ")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "│ clear ")
}

func TestShellFits(t *testing.T) {
	t.Parallel()

	for _, size := range [][2]int{{60, 20}, {80, 24}, {120, 36}, {160, 45}, {300, 90}} {
		t.Run(sizeText(size), func(t *testing.T) {
			t.Parallel()

			m := startShell(t, size[0], size[1])
			s := topAs[*shell](t, m)

			// The cursor is after the last character of the input.
			check := func(at string) {
				t.Helper()
				fits(t, m, at)

				c := m.View().Cursor
				require.NotNil(t, c, at)

				lead := []rune(screenLines(m)[c.Y])[:c.X]
				assert.True(t, strings.HasSuffix(strings.TrimRight(string(lead), " "), "#") ||
					strings.HasSuffix(string(lead), "z"), "%s: %q", at, string(lead))
			}
			check("empty")

			for _, line := range []string{"help", "neofetch", "ls -l posts", "cat posts/nix-everything.md", "env"} {
				press(m, line, "enter")
				check(line)
			}

			for range shellInput {
				press(m, "z")
				check("long input")
			}

			press(m, "pgup")
			fits(t, m, "scrolled")
			assert.Nil(t, m.View().Cursor)
			assert.Contains(t, strings.Join(screenLines(m), "\n"), " of ")

			for range 400 {
				m.Update(tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelUp})
			}

			assert.Contains(t, strings.Join(screenLines(m), "\n"), "Type help for the commands")
			press(m, "pgdown")
			assert.Positive(t, s.up)
			press(m, "z")
			assert.Zero(t, s.up, "a key shows the end again")
			check("back at the end")

			for _, next := range [][2]int{{60, 20}, {40, 10}, {200, 60}} {
				resize(m, next[0], next[1])

				if !m.small() {
					check("resized")
				}
			}
		})
	}
}

// The path of the release is longer than a row of a narrow window.
func TestShellWrapsTheDirectory(t *testing.T) {
	t.Parallel()

	const dir = "/var/lib/etcd/secrets/sh.helm.release.v1.coffee-operator.v1 # "

	m := startShell(t, 160, 45)
	press(m, "cd secrets/sh.helm.release.v1.coffee-operator.v1", "enter", "echo hello", "enter", "z")

	for w := minWidth; w <= 80; w++ {
		at := sizeText([2]int{w, minHeight})
		resize(m, w, minHeight)
		fits(t, m, at)

		c := m.View().Cursor
		require.NotNil(t, c, at)

		lines := screenLines(m)
		assert.True(t, strings.HasSuffix(string([]rune(lines[c.Y])[:c.X]), "z"), at)

		// The text of the shell, with each row padded to the full room.
		room := w - 4

		var text strings.Builder

		for _, l := range lines[:c.Y+1] {
			if r := []rune(l); len(r) == w && r[0] == '│' {
				text.WriteString(string(r[2 : 2+room]))
			}
		}

		for _, line := range []string{dir + "echo hello", "hello", dir + "z"} {
			assert.Contains(t, text.String(), line+blanks((room-width(line)%room)%room), at)
		}
	}
}

func sizeText(s [2]int) string { return fmt.Sprintf("%dx%d", s[0], s[1]) }

// A second column of keys has room for one key per row of the header.
func TestHeaderLimitsTheKeys(t *testing.T) {
	t.Parallel()

	m := start(t, 160, 45)
	press(m, ":pods", "enter")
	require.Greater(t, len(m.hints()), 2*headerRows)
	assert.Contains(t, strings.Join(screenLines(m)[:headerRows], "\n"), "<s>")
	fits(t, m, "pods")
}
