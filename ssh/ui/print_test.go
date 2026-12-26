package ui

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func newApp(t *testing.T) *App {
	t.Helper()

	site, err := loadSite()
	require.NoError(t, err)

	return New(site)
}

func TestRun(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	tcs := map[string]struct {
		line string
		want string
	}{
		"list": {line: "posts", want: `(?m)^NAME +TITLE +SERIES +CATEGORIES +WORDS +READ +AGE$`},
		"rows of a list": {
			line: "posts",
			want: `(?m)^nix-everything +Nix Everything +<none> +Nix, AI +\d+ +16 min +\w+$`,
		},
		"alias in upper case": {line: "Repos", want: `(?m)^kat +Go +\d+`},
		"links":               {line: "links", want: `(?m)^email +me@jacobcolvin\.com$`},
		"events": {
			line: "events",
			want: `(?m)^\w+ +Normal +Graduated +education/\S+ +B\.S\. Information Technology$`,
		},
		"events of one resource": {
			line: "get events role/ict-co-op",
			want: `^AGE .*\n\w+ +Normal +Completed .*\n\w+ +Normal +Hired .*\n$`,
		},
		"post of an event":    {line: "ev post/nix-everything", want: `^Nix Everything\n`},
		"project of an event": {line: "timeline kat", want: `^Name: +kat\nKind: +Project\n`},
		"sponsors":            {line: "sponsors", want: `(?m)^andrew-brown +github\.com/`},
		"CV":                  {line: "cv", want: `(?s)^Jacob Colvin\n.*\nAbout\n.*\nRoles\n.*\nEducation\n`},
		"list of the CV": {
			line: "get cv",
			want: `(?m)^role/lead-software-engineer +Platform Engineering +Running`,
		},
		"cells without a value": {line: "get cv", want: `(?m)^project/kat +Go, .* +<none> +<none> +<none> +<none>$`},
		"post": {
			line: "post nix-everything",
			want: `^Nix Everything\n4 November 2026 .*\n\nI think Nix`,
		},
		"list of one post": {line: "get posts nix-everything", want: `^NAME .*\nnix-everything .*\n$`},
		"project":          {line: "projects KAT", want: `^Name: +kat\nKind: +Project\n`},
		"entry of the CV": {
			line: "cv lead-software-engineer",
			want: `^Name: +lead-software-engineer\nKind: +Role\n`,
		},
		"entry of the CV by path": {line: "cv project/kat", want: `^Name: +kat\nKind: +Project\n`},
		"YAML":                    {line: "posts nix-everything -o yaml", want: `^apiVersion: .*\nkind: Post\n`},
		"option before the name":  {line: "get -o yaml cv role/ict-co-op", want: `^apiVersion: .*\nkind: Role\n`},
		"other forms of option":   {line: "links email --output=yaml", want: `^apiVersion: .*\nkind: Link\n`},
		"help":                    {line: "help", want: `(?s)^COMMANDS\n  posts \[NAME\] .*\n  cv\.pdf .*-o yaml`},
		"help option":             {line: "cv --help", want: `^COMMANDS\n`},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			out, ok := a.Run(tc.line, 0, colorprofile.NoTTY)
			assert.True(t, ok)
			assert.Regexp(t, tc.want, string(out))
			assert.NotContains(t, string(out), "\x1b")
			assert.True(t, strings.HasSuffix(string(out), "\n"))
		})
	}
}

func TestRunFails(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	tcs := map[string]struct {
		line, want string
		width      int
		short      bool // whether the output leaves out the list of commands
	}{
		"unknown command":        {line: "cat /etc/passwd", want: `"cat" is not a command.`},
		"command of the app":     {line: "quit", want: `"quit" is not a command.`},
		"refused change":         {line: "delete post/nix-everything", want: `"delete" is not a command.`},
		"table of a change":      {line: "get scale", want: `"scale" is not a command.`},
		"hidden command":         {line: encoreName, want: `"rr" is not a command.`},
		"start of a command":     {line: "p", want: `"p" is not a command.`},
		"blank":                  {line: " ", want: "Give the name of a command."},
		"get without a kind":     {line: "get", want: "Give the name of a command."},
		"format":                 {line: "posts -o json", want: `The only option is "-o yaml".`},
		"option":                 {line: "cv -x", want: `The only option is "-o yaml".`},
		"option without a value": {line: "cv -o", want: `The only option is "-o yaml".`},
		"two names":              {line: "posts a b", want: "A command takes at most one NAME."},
		"unknown name": {
			line:  "blog a",
			want:  `No post has the name "a". Run "get posts" to list the names.`,
			short: true,
		},
		"unknown event": {
			line:  "events a",
			want:  `No event has the name "a". Run "get events" to list the names.`,
			short: true,
		},
		"PDF with a name":   {line: "cv.pdf kat", want: "The command cv.pdf takes no get,"},
		"PDF with a format": {line: "cv.pdf -o yaml", want: "The command cv.pdf takes no get,"},
		"PDF as a list":     {line: "get cv.pdf", want: "The command cv.pdf takes no get,"},
		"PDF in a terminal": {line: "cv.pdf", width: 80, want: "A PDF is not text.", short: true},
		"escape codes": {
			line: "\x1b[31m\u202e\xff" + strings.Repeat("x", 5000),
			want: `"[31m` + "\ufffd" + "xxx",
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			out, ok := a.Run(tc.line, tc.width, colorprofile.NoTTY)
			assert.False(t, ok)

			first, rest, _ := strings.Cut(string(out), "\n")
			assert.True(t, strings.HasPrefix(first, tc.want), "%q", first)
			assert.Less(t, len(first), 100)
			assert.NotContains(t, string(out), "\x1b")
			assert.NotContains(t, rest, encoreName+" ")

			if tc.short {
				assert.Empty(t, rest)
			} else {
				assert.True(t, strings.HasPrefix(rest, "\nCOMMANDS\n"), "%q", rest)
			}
		})
	}
}

func TestRunPDF(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	out, ok := a.Run("cv.pdf", 0, colorprofile.NoTTY)
	assert.True(t, ok)
	assert.True(t, bytes.HasPrefix(out, []byte("%PDF-")))
	assert.Equal(t, a.site.CVPDF, out)
}

// Plain text ends with the links whose addresses it does not show.
func TestRunListsLinks(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	demo := "https://github.com/MacroPower/kat/raw/main/docs/assets/demo.gif"

	out, ok := a.Run("posts introducing-kat", 0, colorprofile.NoTTY)
	assert.True(t, ok)

	_, links, ok := strings.Cut(string(out), "\n\nLinks\n\n")
	require.True(t, ok)
	assert.Contains(t, links, "- View image: demo: "+demo+"\n")
	assert.Contains(
		t,
		links,
		"- default configuration: https://github.com/MacroPower/kat/blob/main/pkg/config/config.yaml\n",
		"a link that wraps",
	)
	assert.NotContains(t, links, "- github.com/", "a link that shows its address")

	for _, line := range []string{"get posts introducing-kat", "posts introducing-kat -o yaml", "cv"} {
		out, ok := a.Run(line, 0, colorprofile.NoTTY)
		assert.True(t, ok)
		assert.NotContains(t, string(out), "\nLinks\n", line)
	}

	out, ok = a.Run("posts introducing-kat", 80, colorprofile.TrueColor)
	assert.True(t, ok)
	assert.Contains(t, string(out), ";"+demo+"\a", "a terminal opens the link itself")
	assert.NotContains(t, ansi.Strip(string(out)), "\nLinks\n")
}

func TestLinkList(t *testing.T) {
	t.Parallel()

	link := func(url, text string) string { return "\x1b]8;id=1;" + url + "\a" + text + "\x1b]8;;\a" }
	a, b := "https://a.io/x-y/", "https://b.io"

	tcs := map[string]struct {
		lines []string
		want  []string
	}{
		"no links": {lines: []string{"text"}},
		"two links": {
			lines: []string{link(a, "A") + " and " + link(b, "B")},
			want:  []string{"- A: " + a, "- B: " + b},
		},
		"repeated link": {
			lines: []string{link(a, "A"), link(b, "B"), link(a, "A")},
			want:  []string{"- A: " + a, "- B: " + b},
		},
		"one target": {
			lines: []string{link(a, "A") + ", " + link(a, "B")},
			want:  []string{"- A: " + a, "- B: " + a},
		},
		"items, one target": {
			lines: []string{"• " + link(a, "A"), "• " + link(a, "B")},
			want:  []string{"- A: " + a, "- B: " + a},
		},
		"parts of one line": {lines: []string{link(a, "A_") + link(a, "B")}, want: []string{"- A_B: " + a}},
		"wrapped in a quote": {
			lines: []string{"│ " + link(a, "A"), "│ " + link(a, "B")},
			want:  []string{"- A B: " + a},
		},
		"wrapped at a hyphen": {lines: []string{link(a, "A-"), link(a, "B")}, want: []string{"- A-B: " + a}},
		"empty link":          {lines: []string{link(a, "") + "see " + link(a, "A")}, want: []string{"- A: " + a}},
		"address":             {lines: []string{link(a, "a.io/x-y"), "", link(a, a)}},
		"wrapped address":     {lines: []string{link(a, "a.io/"), "  " + link(a, "x-y")}},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got []string

			for _, l := range linkList(tc.lines) {
				got = append(got, plainText(l))
			}

			assert.Equal(t, tc.want, got)
		})
	}
}

// printedViews are the views that the command line prints.
var printedViews = append(slices.Clone(views[1:]), "events")

// Each document of a list is a manifest. A resource with two events has only
// one.
func TestRunYAML(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	for _, view := range printedViews {
		t.Run(view, func(t *testing.T) {
			t.Parallel()

			out, ok := a.Run(view+" -o yaml", 0, colorprofile.NoTTY)
			require.True(t, ok)

			var got []string

			for d := yaml.NewDecoder(bytes.NewReader(out)); ; {
				var doc struct {
					Kind     string `yaml:"kind"`
					Metadata struct {
						Name string `yaml:"name"`
					} `yaml:"metadata"`
				}

				err := d.Decode(&doc)
				if errors.Is(err, io.EOF) {
					break
				}

				require.NoError(t, err)

				got = append(got, strings.ToLower(doc.Kind)+"/"+doc.Metadata.Name)
			}

			var want []string

			for _, r := range newTable(view, a.site, today).visible() {
				if !slices.Contains(want, r.res.path()) {
					want = append(want, r.res.path())
				}
			}

			assert.Equal(t, want, got)
		})
	}
}

// Every command of the bar that shows content also prints it. The others are
// only for the app. A new command that does not print fails this test until app
// names it.
func TestRunTakesEachCommand(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	list, _ := a.Run(helpCommand, 0, colorprofile.NoTTY)
	app := []string{
		"home", deleteCommand, editCommand, scaleCommand, "aliases", "quit", podsView, secretsView, helmCommand,
	}

	for _, c := range commands {
		isApp := slices.Contains(app, c.names[0])

		want, ok := a.Run(c.names[0], 0, colorprofile.NoTTY)
		assert.Equal(t, !isApp, ok, c.names[0])

		for _, name := range c.names[1:] {
			out, ok := a.Run(name, 0, colorprofile.NoTTY)
			assert.Equal(t, !isApp, ok, name)

			if !isApp {
				assert.Equal(t, string(want), string(out), name)
			}
		}

		assert.Equal(t, !isApp, strings.Contains(string(list), "\n  "+c.names[0]+" "), c.names[0])

		if !isApp && c.names[0] != helpCommand {
			assert.Equal(t, c.names[0], newTable(c.names[0], a.site, today).kind, "a table of its own")
		}
	}
}

// The names that a list prints are the names that the command takes.
func TestRunTakesEachName(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	for _, view := range printedViews {
		list := newTable(view, a.site, today)
		col := slices.IndexFunc(list.cols, func(c column) bool { return c.title == "NAME" || c.title == "OBJECT" })

		for _, r := range list.rows {
			name := r.cells[col].text
			out, ok := a.Run(view+" "+name+" -o yaml", 0, colorprofile.NoTTY)
			assert.True(t, ok, name)
			assert.Equal(t, 1, strings.Count(string(out), "\nkind: "+r.res.kind+"\n"), name)
		}
	}
}

func TestRunInTerminal(t *testing.T) {
	t.Parallel()

	a := newApp(t)

	colors := map[colorprofile.Profile]string{
		colorprofile.TrueColor: "38;2;224;108;117",
		colorprofile.ANSI256:   "38;5;168", // not the color that a conversion picks
	}
	for profile, want := range colors {
		out, ok := a.Run("cv", 80, profile)
		assert.True(t, ok)
		assert.Contains(t, string(out), want)
		assert.NotRegexp(t, `\x1b\[[0-9;]+m\x1b\[m`, string(out), "no styles without text")
	}

	for _, line := range []string{
		"posts", "projects", "get cv", "events", "links", "cv", "posts nix-everything", "cv kat", "projects -o yaml",
	} {
		for _, w := range []int{60, 80, 120} {
			styled, ok := a.Run(line, w, colorprofile.TrueColor)
			assert.True(t, ok)

			// Only plain text lists the links.
			out, _ := a.Run(line, w, colorprofile.NoTTY)
			plain, links, listed := strings.Cut(string(out), "\n\nLinks\n\n")
			assert.Equal(t, line == "posts nix-everything", listed, line)

			if listed {
				assert.True(t, strings.HasPrefix(links, "- Nix: https://nixos.org/\n"), "%q", links)

				plain += "\n"
			}

			lines := strings.Split(ansi.Strip(string(styled)), "\n")

			for i, l := range lines {
				lines[i] = strings.TrimRight(l, " ")

				// A URL has no space to break at.
				if !strings.Contains(l, "https://") {
					assert.LessOrEqual(t, width(lines[i]), w, "%s at %d", line, w)
				}
			}

			assert.Equal(t, plain, strings.Join(lines, "\n"))
		}
	}

	// A terminal can claim any size.
	_, ok := a.Run("cv", 1, colorprofile.TrueColor)
	assert.True(t, ok)
}
