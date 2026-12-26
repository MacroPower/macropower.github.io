package ui

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

const (
	// Unfolded is a width that keeps each text of a manifest on one line.
	unfolded = 1000

	// Unlimited is the width of output that does not go to a terminal. Only
	// text to read wraps there.
	unlimited = 1 << 20

	// PrintMin is the least width that output wraps to.
	printMin = 40
)

// The names that only the command line has, beside those of [commands].
const (
	getCommand  = "get"
	pdfCommand  = "cv.pdf"
	helpCommand = "help"
)

var (
	// Resets matches a run of styles without text that ends with a reset.
	// Glamour writes so many of them that a post is several times larger with
	// them. The app does not need this, because Bubble Tea drops them.
	resets = regexp.MustCompile(`(?:\x1b\[[0-9;]*m)*\x1b\[0?m`)

	// Hyperlink matches a link in styled text, or the part of it on one line.
	hyperlink = regexp.MustCompile(`\x1b\]8;[^;]*;([^\a]+)\a(.*?)\x1b\]8;;\a`)

	// LinkBreak matches what is between two parts of a link that wraps. The
	// lines of a quote start with a bar.
	linkBreak = regexp.MustCompile(`^ *\n[ │]*$`)
)

// request is a parsed command line.
type request struct {
	view string // a [printed] name of [commands], or pdfCommand
	name string // of a resource, or empty for all of them
	list bool   // whether get came first, which always prints a table
	yaml bool
}

// Run returns what the command in line prints, and whether the command
// succeeded. The output of a command that failed is for the standard error.
// W is the width of the terminal, or 0 without one.
func (a *App) Run(line string, w int, colors colorprofile.Profile) ([]byte, bool) {
	req, problem := parseRequest(strings.Fields(line))
	if problem != "" {
		return encode(append([]string{problem, ""}, usage()...), colors), false
	}

	if req.view == pdfCommand && w == 0 {
		return a.site.CVPDF, true
	}

	lines, ok := a.print(req, w, colors, time.Now())

	return encode(lines, colors), ok
}

// print returns the styled lines that req asks for, or a complaint and false.
func (a *App) print(req request, w int, colors colorprofile.Profile, now time.Time) ([]string, bool) {
	switch req.view {
	case helpCommand:
		return usage(), true
	case pdfCommand:
		return []string{"A PDF is not text. Run ssh without -t, and send the output to a file."}, false
	}

	t := newTable(req.view, a.site, now)
	rows := t.visible()

	if req.name != "" {
		i := slices.IndexFunc(rows, func(r record) bool {
			return strings.EqualFold(r.res.name, req.name) || strings.EqualFold(r.res.path(), req.name)
		})
		if i < 0 {
			return []string{fmt.Sprintf(`No %s has the name %q. Run "get %s" to list the names.`,
				t.noun[0], echo(req.name), req.view)}, false
		}

		// A resource can have more than one event.
		res := rows[i].res
		rows = slices.DeleteFunc(rows, func(r record) bool { return r.res != res })
	}

	room := unlimited
	if w > 0 {
		room = max(w, printMin)
	}

	switch text := min(room, measure); {
	case req.yaml:
		return manifests(rows, min(room, unfolded)), true
	case req.list || req.name == "" && req.view != "cv":
		return t.print(rows, room), true
	case req.name == "":
		return article(cvReader(a.books, a.site, now).build(text, room), colors), true
	case rows[0].res.post != nil:
		return article(postReader(a.books, rows[0].res, false).build(text, room), colors), true
	default:
		return rows[0].res.describe(text), true
	}
}

// parseRequest reads a command line such as "get posts -o yaml". It returns
// what is wrong with a command line that it does not understand.
func parseRequest(args []string) (request, string) {
	const badOption = `The only option is "-o yaml".`

	flags := flag.NewFlagSet("", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	format := flags.String("o", "", "")
	flags.StringVar(format, "output", "", "")

	// Options can follow the words.
	var words []string

	for len(args) > 0 {
		err := flags.Parse(args)
		if errors.Is(err, flag.ErrHelp) {
			return request{view: helpCommand}, ""
		}

		if err != nil {
			return request{}, badOption
		}

		args = flags.Args()
		if len(args) > 0 {
			words, args = append(words, args[0]), args[1:]
		}
	}

	req := request{yaml: *format == "yaml"}
	if *format != "" && !req.yaml {
		return request{}, badOption
	}

	if len(words) > 0 && strings.EqualFold(words[0], getCommand) {
		req.list, words = true, words[1:]
	}

	if len(words) == 0 {
		return request{}, "Give the name of a command."
	}

	req.view = commandView(words[0])
	if req.view == "" {
		return request{}, fmt.Sprintf("%q is not a command.", echo(words[0]))
	}

	if len(words) > 2 {
		return request{}, "A command takes at most one NAME."
	}

	if len(words) == 2 {
		req.name = words[1]
	}

	if req.view == pdfCommand && req != (request{view: pdfCommand}) {
		return request{}, "The command cv.pdf takes no get, no NAME, and no options."
	}

	return req, ""
}

// commandView returns the view of a [request] for a command, or "". Unlike the
// command bar, it does not complete a name, because nobody sees the completion.
func commandView(name string) string {
	name = strings.ToLower(name)
	if name == pdfCommand {
		return name
	}

	for _, c := range commands {
		if slices.Contains(c.names, name) && printed(c.names[0]) {
			return c.names[0]
		}
	}

	return ""
}

// printed reports whether a command of the bar also works on the command line.
// Only the commands that show content do. [newTable] must know each of them
// except help, because it shows the sponsors for a name that it does not know.
func printed(name string) bool {
	return name == helpCommand || name == "events" || slices.Contains(views[1:], name)
}

// echo returns text of the visitor that is safe to print.
func echo(s string) string { return cut(strings.Map(visitor.Printable, s), 30) }

// usage lists the commands.
func usage() []string {
	const names = 20

	out := []string{sStrong.Render("COMMANDS")}
	put := func(name, what string) {
		out = append(out, "  "+sKey.Render(pad(name, names))+sText.Render(what))
	}

	for _, c := range commands {
		if name := c.names[0]; name != helpCommand && printed(name) {
			put(name+" [NAME]", c.what)
		}
	}

	put(pdfCommand, "The CV as a PDF file")
	put(helpCommand, "This list")

	out = append(out, "", sStrong.Render("OPTIONS"))

	put("-o yaml", "Print YAML")

	return append(out, "",
		sText.Render(`Add a NAME to print one post or one entry. "get cv" lists the names in the CV.`),
		sText.Render("Run ssh without a command to open the app."),
	)
}

// manifests renders the resources of rows as the documents of one YAML stream.
// A resource with more than one row gets one document.
func manifests(rows []record, w int) []string {
	var out []string

	seen := map[*resource]bool{}

	for _, r := range rows {
		if seen[r.res] {
			continue
		}

		seen[r.res] = true

		if len(out) > 0 {
			out = append(out, sText.Render("---"))
		}

		out = append(out, r.res.yaml(w)...)
	}

	return out
}

// print renders rows, which are rows of t, without a frame. No cell is empty,
// so that a program can split the rows into columns. T must not be on a screen.
func (t *table) print(rows []record, w int) []string {
	for _, r := range t.rows {
		for i, c := range r.cells {
			if c.text == "" {
				r.cells[i].text = none
			}
		}
	}

	t.sortCol = -1 // no arrow in the header

	ps := t.places(w)
	out := []string{t.header(ps).styled.String()}

	for _, r := range rows {
		out = append(out, t.line(r, ps).styled.String())
	}

	// A row starts with the blank column that a frame has.
	for i, l := range out {
		out[i] = strings.TrimPrefix(l, " ")
	}

	return out
}

// article returns the lines of p. When colors does not allow escape codes, a
// list of the links follows, because the text then does not hold their targets.
func article(p page, colors colorprofile.Profile) []string {
	if colors > colorprofile.NoTTY {
		return p.lines
	}

	links := linkList(p.lines)
	if len(links) == 0 {
		return p.lines
	}

	return slices.Concat(p.lines, []string{"", sStrong.Render("Links"), ""}, links)
}

// linkList returns one line for each link in styled lines, except for a link
// that shows its own address.
func linkList(lines []string) []string {
	type link struct{ text, url string }

	var links []link

	s := strings.Join(lines, "\n")
	end := 0 // of the last link

	for _, m := range hyperlink.FindAllStringSubmatchIndex(s, -1) {
		l := link{text: ansi.Strip(s[m[4]:m[5]]), url: s[m[2]:m[3]]}
		if l.text == "" { // Glamour writes empty links at the start of a list item.
			continue
		}

		gap := ansi.Strip(s[end:m[0]])
		wraps := linkBreak.MatchString(gap)

		if n := len(links); n > 0 && links[n-1].url == l.url && (gap == "" || wraps) {
			if last := &links[n-1]; wraps && !strings.HasSuffix(last.text, "-") {
				last.text += " " + l.text
			} else {
				last.text += l.text
			}
		} else {
			links = append(links, l)
		}

		end = m[1]
	}

	var out []string

	for _, l := range links {
		if address(strings.ReplaceAll(l.text, " ", "")) == address(l.url) {
			continue
		}

		if line := sText.Render("- " + l.text + ": " + l.url); !slices.Contains(out, line) {
			out = append(out, line)
		}
	}

	return out
}

// encode joins styled lines and keeps only the escape codes that colors allows.
func encode(lines []string, colors colorprofile.Profile) []byte {
	if colors <= colorprofile.NoTTY {
		plain := make([]string, len(lines))
		for i, l := range lines {
			plain[i] = plainText(l)
		}

		return []byte(strings.Join(plain, "\n") + "\n")
	}

	var out bytes.Buffer

	text := resets.ReplaceAllString(strings.Join(lines, "\n"), "\x1b[m")
	w := colorprofile.Writer{Forward: &out, Profile: colors}
	fmt.Fprintln(&w, reducer(colors)(text)) //nolint:errcheck // A buffer takes everything.

	return out.Bytes()
}
