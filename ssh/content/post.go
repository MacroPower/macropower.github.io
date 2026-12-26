package content

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
	"unicode"

	"github.com/BurntSushi/toml"
)

// postPermalink is the permalinks.posts pattern that [postURL] implements.
const postPermalink = "/posts/:year/:month/:title/"

const frontMatterFence = "+++"

var (
	errNoFrontMatter = errors.New("no TOML front matter between +++ lines")
	errNoTitle       = errors.New("front matter has no title")
	errNoDate        = errors.New("front matter has no date")
)

type frontMatter struct {
	Title       string   `toml:"title"`
	Description string   `toml:"description"`
	Slug        string   `toml:"slug"`
	URL         string   `toml:"url"`
	Draft       bool     `toml:"draft"`
	Date        date     `toml:"date"`
	PublishDate date     `toml:"publishDate"`
	ExpiryDate  date     `toml:"expiryDate"`
	Categories  []string `toml:"categories"`
	Series      []string `toml:"series"`
	Build       struct {
		Render any `toml:"render"`
		List   any `toml:"list"`
	} `toml:"build"`
}

// listed reports whether the website has a page for the post and links to it.
func (f frontMatter) listed() bool {
	always := func(v any) bool { return v == nil || v == "always" || v == true }
	return always(f.Build.Render) && always(f.Build.List)
}

// date is a front matter date, which Hugo accepts as a TOML date or a string.
// A date without a zone is in UTC, the default of Hugo's timeZone setting.
type date struct{ time.Time }

// UnmarshalTOML implements [toml.Unmarshaler].
func (d *date) UnmarshalTOML(v any) error {
	switch v := v.(type) {
	case time.Time:
		d.Time = v
		// The parser puts dates without a zone in the zone of the machine and
		// marks them with these location names.
		switch v.Location().String() {
		case "datetime-local", "date-local":
			d.Time = time.Date(v.Year(), v.Month(), v.Day(), v.Hour(), v.Minute(), v.Second(), v.Nanosecond(), time.UTC)
		}

		return nil

	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", time.DateTime, "2006-01-02 15:04", time.DateOnly} {
			t, err := time.Parse(layout, v)
			if err == nil {
				d.Time = t
				return nil
			}
		}
	}

	return fmt.Errorf("%v is not a date such as 2006-01-02 or 2006-01-02T15:04:05Z", v)
}

// parsePost returns the post in the file name, and whether a production Hugo
// build at the time now publishes it.
func parsePost(name string, raw []byte, base *url.URL, now time.Time) (Post, bool, error) {
	head, body, ok := splitFrontMatter(string(raw))
	if !ok {
		return Post{}, false, errNoFrontMatter
	}

	var fm frontMatter

	err := toml.Unmarshal([]byte(head), &fm)
	if err != nil {
		return Post{}, false, fmt.Errorf("front matter: %w", err)
	}

	if fm.PublishDate.IsZero() {
		fm.PublishDate = fm.Date
	}

	if fm.Date.IsZero() {
		fm.Date = fm.PublishDate
	}

	switch {
	case fm.Draft, !fm.listed(), fm.PublishDate.After(now), !fm.ExpiryDate.IsZero() && fm.ExpiryDate.Before(now):
		return Post{}, false, nil
	case fm.Title == "":
		return Post{}, false, errNoTitle
	case fm.Date.IsZero():
		return Post{}, false, errNoDate
	}

	link := postURL(base, fm.Date.Time, fm.Title)
	if fm.URL != "" {
		link = base.JoinPath(fm.URL) //nolint:gosec // The author of the post sets the URL.
		if path.Ext(link.Path) == "" {
			link = link.JoinPath("/")
		}
	}

	text, err := cleanBody(body, link)
	if err != nil {
		return Post{}, false, err
	}

	p := Post{
		Slug:        fm.Slug,
		Title:       fm.Title,
		Description: strings.TrimSpace(fm.Description),
		Date:        fm.Date.Time,
		Categories:  fm.Categories,
		Body:        text,
		URL:         link.String(),
	}
	if p.Slug == "" {
		p.Slug = fileSlug(name)
	}

	p.Words = countWords([]byte(p.Body))
	if len(fm.Series) > 0 {
		p.Series = fm.Series[0]
	}

	return p, true, nil
}

// fileSlug returns the name of a post's file, or of its directory when the
// post is a page bundle.
func fileSlug(name string) string {
	if path.Base(name) == "index.md" {
		return path.Base(path.Dir(name))
	}

	return strings.TrimSuffix(path.Base(name), ".md")
}

// splitFrontMatter returns the text between the first two +++ lines and the
// text after them. It reports false for a file without those lines.
func splitFrontMatter(s string) (string, string, bool) {
	s = strings.ReplaceAll(strings.TrimPrefix(s, "\ufeff"), "\r\n", "\n")
	first, rest, _ := strings.Cut(s, "\n")
	if strings.TrimRight(first, " \t") != frontMatterFence {
		return "", "", false
	}

	var b strings.Builder

	for line := range strings.Lines(rest) {
		if strings.TrimSpace(line) == frontMatterFence {
			return b.String(), rest[b.Len()+len(line):], true
		}

		b.WriteString(line)
	}

	return "", "", false
}

// postURL returns the URL that Hugo gives a post under [postPermalink].
func postURL(base *url.URL, d time.Time, title string) *url.URL {
	//nolint:gosec // PathEscape escapes the title.
	return base.JoinPath("posts", d.Format("2006"), d.Format("01"), url.PathEscape(urlize(title)), "/")
}

// urlize turns a title into a path segment as Hugo does. Hugo sanitizes the
// title, reads the result as an escaped URL, and sanitizes it again, so a plus
// sign becomes a hyphen.
func urlize(title string) string {
	s := sanitizePath(strings.NewReplacer("/", "-", `\`, "-").Replace(title))

	u, err := url.QueryUnescape(s)
	if err == nil {
		s = u
	}

	return strings.ToLower(sanitizePath(s))
}

// sanitizePath drops the characters that Hugo does not allow in a path and
// puts one hyphen in the place of each run of spaces.
func sanitizePath(s string) string {
	var b strings.Builder

	space, hyphen := false, false

	for i, r := range s {
		if !allowedInPath(s[i:], r) {
			space = space || b.Len() > 0 && !hyphen && unicode.IsSpace(r)
			continue
		}

		hyphen = r == '-'
		if space && !hyphen {
			b.WriteByte('-')
		}

		space = false

		b.WriteRune(r)
	}

	return b.String()
}

// allowedInPath reports whether Hugo keeps r, the first character of rest, in
// a path.
func allowedInPath(rest string, r rune) bool {
	if r == '%' {
		return len(rest) > 2 && isHex(rest[1]) && isHex(rest[2])
	}

	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || strings.ContainsRune("._+~-@", r)
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}
