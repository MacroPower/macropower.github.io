package ui

import (
	"compress/gzip"
	"encoding/base64"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// shellCommand is a program of a [shell]. It returns its output, which the next
// command of a pipe gets as input.
type shellCommand struct {
	run  func(s *shell, args []string, input string) string
	name string
	what string
}

// shellCommands returns the commands in the order of their names.
func shellCommands() []shellCommand {
	return []shellCommand{
		{name: "base64", what: "Encode a file, or decode it with -d", run: runBase64},
		{name: "cat", what: "Print files", run: runCat},
		{name: "cd", what: "Change the directory", run: runCd},
		{name: "clear", what: "Clear the screen", run: runClear},
		{name: "echo", what: "Print the arguments", run: runEcho},
		{name: "env", what: "Print the variables", run: runEnv},
		{name: "exit", what: "Go back to the pods, as ctrl-d does", run: runExit},
		{name: "gunzip", what: "Decompress a file, or the output of a pipe", run: runGunzip},
		{name: "help", what: "Print this list", run: runHelp},
		{name: "ls", what: "List files, also with -l or -a", run: runLs},
		{name: "neofetch", what: "Print facts about this pod", run: runNeofetch},
		{name: "pwd", what: "Print the directory", run: runPwd},
		{name: "rm", what: "Remove files", run: runRm},
		{name: "whoami", what: "Print the user", run: runWhoami},
	}
}

// run runs a line, which can hold commands with pipes between them.
func (s *shell) run(line string) {
	parsed, problem := s.parse(line)
	if problem != "" {
		s.failf("sh: %s", problem)

		return
	}

	stages, ok := s.expand(parsed)
	if !ok {
		s.failf("sh: Argument list too long")

		return
	}

	out, cut := "", false

	for _, words := range stages {
		in := out[:min(len(out), shellOutBytes)]
		cut = cut || len(in) < len(out)
		out = ""

		i := slices.IndexFunc(shellCommands(), func(c shellCommand) bool { return c.name == words[0] })
		if i < 0 {
			s.failf("sh: %s: not found", words[0])

			continue
		}

		out = shellCommands()[i].run(s, words[1:], in)
	}

	s.print(out, cut)
}

// shellVar matches a variable such as $HOME or ${HOME}.
var shellVar = regexp.MustCompile(`^\$(?:([A-Za-z_]\w*)|\{([A-Za-z_]\w*)\})`)

// parse splits a line into the words of each command, or returns what is wrong
// with the line. A line without words has no commands.
func (s *shell) parse(line string) ([][]shellWord, string) {
	var (
		stages  [][]shellWord
		words   []shellWord
		word    strings.Builder
		pattern strings.Builder // the pattern of word
		open    bool            // whether a word began, which quotes can leave empty
		quote   rune
	)

	end := func() {
		if open {
			words = append(words, shellWord{text: word.String(), pattern: pattern.String()})
		}

		word.Reset()
		pattern.Reset()

		open = false
	}
	literal := func(s string) {
		word.WriteString(s)
		pattern.WriteString(literalPattern.Replace(s))

		open = true
	}
	env := s.env()

	for i := 0; i < len(line); {
		rest := line[i:]
		r, n := utf8.DecodeRuneInString(rest)
		i += n

		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == '\'':
			literal(rest[:n])
		case r == '$':
			if v := shellVar.FindStringSubmatch(rest); v != nil {
				i += len(v[0]) - n

				if value := env[v[1]+v[2]]; value != "" {
					literal(value)
				}
			} else {
				literal("$")
			}

		case r == '\\' && i < len(line):
			r, n = utf8.DecodeRuneInString(line[i:])
			if quote == '"' && !strings.ContainsRune("$`\"\\", r) {
				literal(`\`) // double quotes keep it before other characters
			}

			literal(line[i : i+n])

			i += n

		case quote != 0:
			literal(rest[:n])
		case r == '\'', r == '"':
			quote, open = r, true
		case r == ' ':
			end()
		case r == '|':
			end()

			if len(words) == 0 {
				return nil, `syntax error: unexpected "|"`
			}

			stages, words = append(stages, words), nil

		case r == '>':
			to := strings.Fields(strings.TrimLeft(line[i:], ">&"))
			if len(to) == 0 {
				return nil, "syntax error: unexpected newline"
			}

			return nil, "can't create " + to[0] + ": Read-only file system"

		case strings.ContainsRune(";&<()`", r):
			return nil, fmt.Sprintf("syntax error: unexpected %q", rest[:n])
		case r == '~' && !open && (len(rest) == 1 || rest[1] == '/' || rest[1] == ' '):
			literal(shellHome)
		case r == '*':
			word.WriteByte('*')
			pattern.WriteByte('*')

			open = true

		default:
			literal(rest[:n])
		}
	}

	end()

	switch {
	case quote != 0:
		return nil, "syntax error: unterminated quoted string"
	case len(words) > 0:
		return append(stages, words), ""
	case len(stages) > 0:
		return nil, "syntax error: unexpected end of file"
	default:
		return nil, ""
	}
}

// env returns the variables. They belong to the simulated pod, so they hold
// nothing from the environment of the server.
func (s *shell) env() map[string]string {
	return map[string]string{
		"ETCD_DATA_DIR":           etcdData,
		"HOME":                    shellHome,
		"HOSTNAME":                s.pod,
		"KUBERNETES_SERVICE_HOST": "10.96.0.1",
		"PATH":                    "/usr/local/bin:/usr/bin:/bin",
		"PWD":                     s.cwd.path(),
		"SHELL":                   "/bin/sh",
	}
}

func (s *shell) coffee() string {
	if s.kube.coffee {
		return "enough"
	}

	return "none"
}

// complete finishes the last word of the input. When more than one name can
// follow, it lists them.
func (s *shell) complete() {
	at := strings.LastIndex(s.input, " ") + 1
	before, last := strings.TrimSpace(s.input[:at]), s.input[at:]

	var names []string

	if before == "" || strings.HasSuffix(before, "|") {
		for _, c := range shellCommands() {
			names = append(names, c.name+" ")
		}
	} else {
		slash := strings.LastIndex(last, "/") + 1
		dir := "./" + last[:slash]

		if strings.HasPrefix(last, "/") {
			dir = last[:slash]
		} else if home, ok := strings.CutPrefix(last[:slash], "~/"); ok {
			dir = shellHome + "/" + home
		}

		n, problem := s.cwd.walk(dir)
		if problem != "" {
			return
		}

		at, last = at+slash, last[slash:]

		for _, k := range n.kids {
			switch {
			case strings.HasPrefix(k.name, ".") && !strings.HasPrefix(last, "."):
			case k.dir():
				names = append(names, k.show())
			default:
				names = append(names, k.name+" ")
			}
		}
	}

	names = slices.DeleteFunc(names, func(n string) bool { return !strings.HasPrefix(n, last) })
	if len(names) == 0 {
		return
	}

	// The names are in order, so what the first and the last one share is what
	// all of them share.
	a, b := names[0], names[len(names)-1]

	n := 0
	for n < min(len(a), len(b)) && a[n] == b[n] {
		n++
	}

	if n > len(last) {
		s.set(s.input[:at] + a[:n])

		return
	}

	s.add(s.prompt())
	s.print(strings.Join(names, "\n"), false)
}

// options removes the options from the arguments of a command. It fails when
// the command does not know one of them.
func (s *shell) options(name, known string, args []string) (string, []string, bool) {
	var (
		opts strings.Builder
		rest []string
	)

	for _, a := range args {
		o, ok := strings.CutPrefix(a, "-")
		if !ok || o == "" {
			rest = append(rest, a)

			continue
		}

		if bad := strings.Trim(o, known); bad != "" {
			s.failf("%s: unrecognized option: %s", name, bad)

			return "", nil, false
		}

		opts.WriteString(o)
	}

	return opts.String(), rest, true
}

// read returns the text of files. Without a file, it returns the input.
func (s *shell) read(name string, files []string, input string) string {
	if len(files) == 0 {
		return input
	}

	var out strings.Builder

	for _, f := range files {
		if out.Len() > shellOutBytes {
			break // nothing after this shows
		}

		n, problem := s.cwd.walk(f)

		switch {
		case f == "-":
			out.WriteString(input)
		case problem != "":
			s.failf("%s: can't open '%s': %s", name, f, problem)
		case n.dir():
			s.failf("%s: read error: %s", name, isDir)
		default:
			out.WriteString(n.text())
		}
	}

	return out.String()
}

func runBase64(s *shell, args []string, input string) string {
	opts, files, ok := s.options("base64", "d", args)
	if !ok {
		return ""
	}

	text := s.read("base64", files, input)

	switch {
	case text == "":
		return ""
	case opts == "":
		return base64.StdEncoding.EncodeToString([]byte(text)) + "\n"
	}

	out, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(text), ""))
	if err != nil {
		s.failf("base64: invalid input")
	}

	return string(out)
}

func runCat(s *shell, args []string, input string) string {
	_, files, ok := s.options("cat", "", args)
	if !ok {
		return ""
	}

	return s.read("cat", files, input)
}

func runCd(s *shell, args []string, _ string) string {
	to := append(args, shellHome)[0]

	n, problem := s.cwd.walk(to)
	if problem == "" && !n.dir() {
		problem = notDir
	}

	if problem != "" {
		s.failf("sh: cd: can't cd to %s: %s", to, problem)

		return ""
	}

	s.cwd = n

	return ""
}

func runClear(s *shell, _ []string, _ string) string {
	s.clear()

	return ""
}

func runEcho(_ *shell, args []string, _ string) string { return strings.Join(args, " ") + "\n" }

func runEnv(s *shell, _ []string, _ string) string {
	var out strings.Builder

	env := s.env()
	for _, k := range slices.Sorted(maps.Keys(env)) {
		out.WriteString(k + "=" + env[k] + "\n")
	}

	return out.String()
}

func runExit(s *shell, _ []string, _ string) string {
	s.done = true

	return ""
}

// runGunzip prints what it decompresses. It stops soon after the limit of a
// pipe, because a short input can hold a very long text.
func runGunzip(s *shell, args []string, input string) string {
	_, files, ok := s.options("gunzip", "cd", args)
	if !ok {
		return ""
	}

	text := s.read("gunzip", files, input)
	if text == "" {
		return ""
	}

	r, err := gzip.NewReader(strings.NewReader(text))
	if err != nil {
		s.failf("gunzip: invalid magic")

		return ""
	}

	out, err := io.ReadAll(io.LimitReader(r, shellOutBytes+1))
	if err != nil {
		s.failf("gunzip: corrupted data")
	}

	return string(out)
}

func runHelp(*shell, []string, string) string {
	var out strings.Builder

	for _, c := range shellCommands() {
		out.WriteString(pad(c.name, 10) + c.what + "\n")
	}

	return out.String()
}

func runLs(s *shell, args []string, _ string) string {
	opts, paths, ok := s.options("ls", "al", args)
	if !ok {
		return ""
	}

	if len(paths) == 0 {
		paths = []string{"."}
	}

	var out strings.Builder

	list := func(n *node, name string) {
		if strings.Contains(opts, "l") {
			mode, size := "dr-xr-xr-x", 0
			if !n.dir() {
				mode, size = "-r--r--r--", len(n.text())
			}

			name = fmt.Sprintf("%s root root %6d %s", mode, size, name)
		}

		out.WriteString(name + "\n")
	}

	for _, p := range paths {
		if out.Len() > shellOutBytes {
			break // nothing after this shows
		}

		n, problem := s.cwd.walk(p)

		switch {
		case problem != "":
			s.failf("ls: %s: %s", p, problem)

			continue

		case !n.dir():
			list(n, p)

			continue

		case len(paths) > 1:
			out.WriteString(p + ":\n")
		}

		for _, k := range n.kids {
			if !strings.HasPrefix(k.name, ".") || strings.Contains(opts, "a") {
				list(k, k.show())
			}
		}
	}

	return out.String()
}

// runNeofetch prints the logo of the site beside facts about the pod. Its lines
// have more than one color, so it adds them itself.
func runNeofetch(s *shell, _ []string, _ string) string {
	user := "root@" + s.pod
	age := uptime(s.kube.clock().Sub(s.kube.pods[etcd].started))
	facts := [][2]string{
		{"", user},
		{"", strings.Repeat("-", len(user))},
		{"OS", "Kitchen Linux"},
		{"Node", nodeName},
		{"Uptime", age},
		{"Disk", "slow"},
		{"Coffee", s.coffee()},
		{"Author", s.site.Name},
		{"Title", s.site.JobTitle},
	}

	for i, f := range facts {
		art := blanks(houseWidth)
		if i < len(houseLines) {
			art = houseLines[i]
		}

		label := ""
		if f[0] != "" {
			label = sField.Render(pad(f[0], 8))
		}

		s.add(shellLine{lead: art + blanks(2) + label, text: f[1]})
	}

	return ""
}

func runPwd(s *shell, _ []string, _ string) string { return s.cwd.path() + "\n" }

func runRm(s *shell, args []string, _ string) string {
	_, files, ok := s.options("rm", "rf", args)
	if !ok {
		return ""
	}

	for _, f := range files {
		_, problem := s.cwd.walk(f)
		if problem == "" {
			problem = "Read-only file system"
		}

		s.failf("rm: can't remove '%s': %s", f, problem)
	}

	return ""
}

func runWhoami(*shell, []string, string) string { return "root\n" }
