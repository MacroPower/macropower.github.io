// Command cvyaml converts the text of the CV to the YAML that package content
// loads. It reads the output of pdftotext -layout from stdin and writes YAML
// to stdout.
//
// It stops with an error at a line that it does not recognize, so a change to
// the layout of the CV never drops text.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

const (
	about      = "ABOUT"
	experience = "EXPERIENCE"
	education  = "EDUCATION"
	projects   = "PROJECTS"
)

const bulletMark = "•"

var (
	errLine    = errors.New("unexpected line")
	errMissing = errors.New("missing")

	// Two or more spaces separate the columns of a line.
	sectionLine   = regexp.MustCompile(`^[A-Z][A-Z &]+$`)
	companyLine   = regexp.MustCompile(`^(.+?)\s{2,}Location: (.+?)\s{2,}Employed: (.+)$`)
	roleLine      = regexp.MustCompile(`^(.+), ([^,]+?)\s{2,}Date: (.+) – (.+)$`)
	educationLine = regexp.MustCompile(`^(.+?) (University .+?)\s{2,}Date: (.+) – (.+)$`)
	projectLine   = regexp.MustCompile(`^(.+?)\s{2,}GitHub stars: (\d+)\s{2,}(\S+/\S+)$`)
	columns       = regexp.MustCompile(`\S\s{2,}\S`)
)

func main() {
	err := run(os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "cvyaml: %v\n", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	b, err := io.ReadAll(in)
	if err != nil {
		return fmt.Errorf("read text: %w", err)
	}

	cv, err := parse(string(b))
	if err != nil {
		return err
	}

	enc := yaml.NewEncoder(out)
	enc.SetIndent(2)

	err = errors.Join(enc.Encode(cv), enc.Close())
	if err != nil {
		return fmt.Errorf("write YAML: %w", err)
	}

	return nil
}

// parser holds the CV read so far.
type parser struct {
	cv       content.CV
	employer string    // employer in the first role line
	section  string    // empty before the first section
	header   int       // lines before the first section
	bullets  *[]string // bullets of the current entry, or nil before one
}

// parse returns the CV in the text that pdftotext -layout prints.
func parse(text string) (content.CV, error) {
	var p parser

	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(strings.ReplaceAll(line, "\f", ""), " \r")
		if line == "" {
			continue
		}

		err := p.line(line)
		if err != nil {
			return content.CV{}, fmt.Errorf("line %d: %w: %q", i+1, err, line)
		}
	}

	err := p.check()
	if err != nil {
		return content.CV{}, err
	}

	return p.cv, nil
}

func (p *parser) line(line string) error {
	if p.section == "" && line != about {
		return p.headerLine(line)
	}

	if sectionLine.MatchString(line) {
		return p.startSection(line)
	}

	switch p.section {
	case about:
		if strings.HasPrefix(line, " ") || columns.MatchString(line) {
			return errLine
		}

		p.cv.About = strings.TrimSpace(p.cv.About + " " + line)

		return nil
	}

	if text, ok := strings.CutPrefix(line, bulletMark); ok {
		if p.bullets == nil || columns.MatchString(text) {
			return errLine
		}

		*p.bullets = append(*p.bullets, strings.TrimSpace(text))

		return nil
	}

	if strings.HasPrefix(line, " ") {
		if p.bullets == nil || len(*p.bullets) == 0 || columns.MatchString(line) {
			return errLine
		}

		(*p.bullets)[len(*p.bullets)-1] += " " + strings.TrimSpace(line)

		return nil
	}

	return p.entry(line)
}

// headerLine checks the lines at the top of the page, which are the name, the
// job title, and the contact details. All of them come from hugo.toml.
func (p *parser) headerLine(line string) error {
	p.header++
	switch {
	case p.header == 1 && sectionLine.MatchString(line):
	case p.header == 2 && !sectionLine.MatchString(line) && !strings.HasPrefix(line, bulletMark):
	case p.header == 3 && strings.HasPrefix(strings.TrimSpace(line), "Location: "):
	default:
		return errLine
	}

	return nil
}

func (p *parser) startSection(name string) error {
	if next := p.nextSection(); name != next {
		return fmt.Errorf("%w: want section %q", errLine, next)
	}

	p.section, p.bullets = name, nil

	return nil
}

// nextSection returns the section that must follow the current one, or an empty
// string after the last.
func (p *parser) nextSection() string {
	order := []string{"", about, experience, education, projects, ""}
	return order[slices.Index(order, p.section)+1]
}

// entry reads the line that starts a company, a role, a degree, or a project.
func (p *parser) entry(line string) error {
	switch p.section {
	case experience:
		if m := companyLine.FindStringSubmatch(line); m != nil && p.cv.Company.Name == "" {
			p.cv.Company = content.Company{Name: m[1], Location: m[2], Dates: strings.ReplaceAll(m[3], "–", "to")}
			return nil
		}

		m := roleLine.FindStringSubmatch(line)
		if m == nil || p.cv.Company.Name == "" {
			return errLine
		}

		if p.employer == "" {
			p.employer = m[2]
		}

		if m[2] != p.employer {
			return fmt.Errorf("%w: the CV has one company, and its first role names %q", errLine, p.employer)
		}

		p.cv.Roles = append(p.cv.Roles, content.Role{Title: m[1], Start: m[3], End: m[4]})
		p.bullets = &p.cv.Roles[len(p.cv.Roles)-1].Bullets

	case education:
		m := educationLine.FindStringSubmatch(line)
		if m == nil || p.cv.Education.Degree != "" {
			return errLine
		}

		p.cv.Education = content.Education{Degree: m[1], School: m[2], Start: m[3], End: m[4]}
		p.bullets = &p.cv.Education.Bullets

	case projects:
		m := projectLine.FindStringSubmatch(line)
		if m == nil {
			return errLine
		}

		stars, err := strconv.Atoi(m[2])
		if err != nil {
			return fmt.Errorf("%w: %w", errLine, err)
		}

		p.cv.Projects = append(p.cv.Projects, content.CVProject{Name: m[1], Stars: stars, Repo: m[3]})
		p.bullets = &p.cv.Projects[len(p.cv.Projects)-1].Bullets
	}

	return nil
}

// check returns an error when a part of the CV is absent or a date is invalid.
func (p *parser) check() error {
	missing := func(what string) error { return fmt.Errorf("%w %s", errMissing, what) }
	next := p.nextSection()

	switch {
	case next != "":
		return missing("section " + next)
	case p.cv.About == "":
		return missing("text in " + about)
	case len(p.cv.Roles) == 0:
		return missing("roles in " + experience)
	case p.cv.Education.Degree == "":
		return missing("degree in " + education)
	case len(p.cv.Education.Bullets) == 0:
		return missing("bullets of " + p.cv.Education.Degree)
	case len(p.cv.Projects) == 0:
		return missing("projects in " + projects)
	}

	for _, r := range p.cv.Roles {
		if len(r.Bullets) == 0 {
			return missing("bullets of " + r.Title)
		}
	}

	for _, r := range p.cv.Projects {
		if len(r.Bullets) == 0 {
			return missing("bullets of " + r.Name)
		}
	}

	return p.cv.Validate()
}
