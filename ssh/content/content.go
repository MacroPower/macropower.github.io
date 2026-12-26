package content

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

// Layouts of the dates in the data files.
const (
	dayLayout   = "2006-01-02"
	monthLayout = "January 2006"
)

// CurrentRole is the [Role] End of the role that Jacob holds now.
const CurrentRole = "Current"

// cvFile is the CV that the website offers for download.
const cvFile = "static/files/ColvinJacobCV.pdf"

// ErrNoSite is the error of [Load] for a file system without a hugo.toml.
var ErrNoSite = errors.New("no Hugo site")

// Site is everything that the app shows.
type Site struct {
	Name     string // Jacob Colvin
	JobTitle string // Lead Software Engineer
	Focus    string // Developer Platforms & Infrastructure
	Email    string
	Host     string // jacobcolvin.com
	Socials  []Social
	Posts    []Post    // newest first
	Projects []Project // most stars first
	Sponsors []Sponsor
	CV       CV
	CVPDF    []byte // the CV as a PDF file
}

// Social is a profile on another site.
type Social struct {
	Name  string `toml:"name"`  // stackoverflow
	Short string `toml:"short"` // so, or empty
	URL   string `toml:"url"`
}

// Display returns the URL as [DisplayURL] shortens it.
func (s Social) Display() string { return DisplayURL(s.URL) }

// DisplayURL returns u without its scheme, a leading www, or a final slash.
func DisplayURL(u string) string {
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	return strings.TrimSuffix(strings.TrimPrefix(u, "www."), "/")
}

// Post is a published blog post.
type Post struct {
	Slug        string
	Title       string
	Description string
	Date        time.Time
	Series      string // empty when the post has no series
	Body        string // markdown without front matter, shortcodes, or HTML
	URL         string // canonical web URL
	Categories  []string
	Words       int
}

// Minutes returns the reading time, computed as Hugo does.
func (p Post) Minutes() int { return max(1, (p.Words+212)/213) }

// Project is a GitHub repository.
type Project struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Language    string   `yaml:"language"`
	Updated     string   `yaml:"updated"` // 2006-01-02
	URL         string   `yaml:"url"`
	Topics      []string `yaml:"topics"`
	MentionedIn []string `yaml:"-"` // the slugs of the posts that link to URL
	Stars       int      `yaml:"stars"`
	Forks       int      `yaml:"forks"`
}

// UpdatedAt returns Updated as a time.
func (p Project) UpdatedAt() time.Time { return parsed(dayLayout, p.Updated) }

// Sponsor is a person or company that sponsors Jacob on GitHub.
type Sponsor struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

// CV is the text of the CV.
type CV struct {
	About     string      `yaml:"about"`
	Company   Company     `yaml:"company"`
	Roles     []Role      `yaml:"roles"` // newest first
	Education Education   `yaml:"education"`
	Projects  []CVProject `yaml:"projects"`
}

// Validate returns an error when a date in the CV does not parse.
func (c CV) Validate() error {
	check := func(name, start, end string) error {
		_, err := time.Parse(monthLayout, start)
		if err != nil {
			return fmt.Errorf("%s: start: %w", name, err)
		}

		if end == CurrentRole {
			return nil
		}

		_, err = time.Parse(monthLayout, end)
		if err != nil {
			return fmt.Errorf("%s: end: %w", name, err)
		}

		return nil
	}
	for _, r := range c.Roles {
		err := check(r.Title, r.Start, r.End)
		if err != nil {
			return err
		}
	}

	return check(c.Education.Degree, c.Education.Start, c.Education.End)
}

// Company is the employer of every [Role].
type Company struct {
	Name     string `yaml:"name"`
	Location string `yaml:"location"`
	Dates    string `yaml:"dates"`
}

// Role is a job title and the time that Jacob held it.
type Role struct {
	Title   string   `yaml:"title"`
	Start   string   `yaml:"start"` // March 2025
	End     string   `yaml:"end"`   // CurrentRole, or February 2025
	Bullets []string `yaml:"bullets"`
}

// StartAt returns the first day of the month that the role started in.
func (r Role) StartAt() time.Time { return parsed(monthLayout, r.Start) }

// EndAt returns the first day of the month that the role ended in. It is the
// zero time for the current role.
func (r Role) EndAt() time.Time { return parsed(monthLayout, r.End) }

// Education is the degree on the CV.
type Education struct {
	Degree  string   `yaml:"degree"`
	School  string   `yaml:"school"`
	Start   string   `yaml:"start"`
	End     string   `yaml:"end"`
	Bullets []string `yaml:"bullets"`
}

// CVProject is a project on the CV.
//
//nolint:govet // The cvyaml command writes the fields in this order.
type CVProject struct {
	Name    string   `yaml:"name"`
	Stars   int      `yaml:"stars"`
	Repo    string   `yaml:"repo"` // MacroPower/kat
	Bullets []string `yaml:"bullets"`
}

// parsed returns the zero time for a value that does not parse. Load rejects
// such values.
func parsed(layout, value string) time.Time {
	t, err := time.Parse(layout, value)
	if err != nil {
		return time.Time{}
	}

	return t
}

// config holds the parts of hugo.toml that the app uses.
type config struct {
	BaseURL    string         `toml:"baseURL"`
	Permalinks map[string]any `toml:"permalinks"`
	Params     struct {
		Author struct {
			Name     string `toml:"name"`
			Email    string `toml:"email"`
			JobTitle string `toml:"jobTitle"`
			Focus    string `toml:"focus"`
		} `toml:"author"`
		Social []Social `toml:"social"`
	} `toml:"params"`
}

// Load reads the site from root, which holds hugo.toml, content, data, and the
// PDF of the CV in static.
// Errors name the file that caused them.
func Load(root fs.FS) (*Site, error) { return load(root, time.Now()) }

func load(root fs.FS, now time.Time) (*Site, error) {
	var cfg config

	b, err := fs.ReadFile(root, "hugo.toml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w", ErrNoSite, err)
	}

	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	err = toml.Unmarshal(b, &cfg)
	if err != nil {
		return nil, fmt.Errorf("hugo.toml: %w", err)
	}

	base, err := url.Parse(cfg.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("hugo.toml: baseURL: %w", err)
	}

	if base.Host == "" {
		return nil, fmt.Errorf("hugo.toml: baseURL %q has no host", cfg.BaseURL)
	}

	if got := cfg.Permalinks["posts"]; got != postPermalink {
		return nil, fmt.Errorf(
			"hugo.toml: permalinks.posts is %v, but the app builds post URLs as %q",
			got,
			postPermalink,
		)
	}

	author := cfg.Params.Author
	s := &Site{
		Name:     author.Name,
		JobTitle: author.JobTitle,
		Focus:    author.Focus,
		Email:    author.Email,
		Host:     base.Host,
		Socials:  cfg.Params.Social,
	}

	err = readYAML(root, "data/projects.yaml", &s.Projects)
	if err != nil {
		return nil, err
	}

	for _, p := range s.Projects {
		_, err := time.Parse(dayLayout, p.Updated)
		if err != nil {
			return nil, fmt.Errorf("data/projects.yaml: %s: updated: %w", p.Name, err)
		}
	}

	slices.SortStableFunc(s.Projects, func(a, b Project) int { return b.Stars - a.Stars })

	err = readYAML(root, "data/sponsors.yaml", &s.Sponsors)
	if err != nil {
		return nil, err
	}

	err = readYAML(root, "data/cv.yaml", &s.CV)
	if err != nil {
		return nil, err
	}

	err = s.CV.Validate()
	if err != nil {
		return nil, fmt.Errorf("data/cv.yaml: %w", err)
	}

	s.CVPDF, err = fs.ReadFile(root, cvFile)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	s.Posts, err = loadPosts(root, base, now)
	if err != nil {
		return nil, err
	}

	findMentions(s)

	return s, nil
}

// findMentions sets the MentionedIn field of every project.
func findMentions(s *Site) {
	for i := range s.Posts {
		body := strings.ToLower(s.Posts[i].Body)

		for j := range s.Projects {
			p := &s.Projects[j]
			if mentions(body, strings.ToLower(p.URL)) {
				p.MentionedIn = append(p.MentionedIn, s.Posts[i].Slug)
			}
		}
	}
}

// mentions reports whether body links to the page at address. A longer URL that
// starts with address does not count. Both must be in lower case.
func mentions(body, address string) bool {
	if address == "" {
		return false
	}

	for {
		_, rest, ok := strings.Cut(body, address)
		if !ok {
			return false
		}

		if rest == "" || !strings.ContainsAny(rest[:1], "abcdefghijklmnopqrstuvwxyz0123456789-_.") {
			return true
		}

		body = rest
	}
}

func readYAML(root fs.FS, name string, into any) error {
	b, err := fs.ReadFile(root, name)
	if err != nil {
		return fmt.Errorf("read file: %w", err)
	}

	err = yaml.Unmarshal(b, into)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}

// loadPosts returns the published posts, newest first.
func loadPosts(root fs.FS, base *url.URL, now time.Time) ([]Post, error) {
	files, err := postFiles(root)
	if err != nil {
		return nil, err
	}

	var posts []Post

	for _, f := range files {
		raw, err := fs.ReadFile(root, f)
		if err != nil {
			return nil, fmt.Errorf("read file: %w", err)
		}

		p, published, err := parsePost(f, raw, base, now)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}

		if published {
			posts = append(posts, p)
		}
	}

	slices.SortStableFunc(posts, func(a, b Post) int { return b.Date.Compare(a.Date) })

	return posts, nil
}

// postFiles returns the markdown file of every post. In a page bundle, which
// is a directory with an index.md, the other markdown files are resources of
// the post and not posts.
func postFiles(root fs.FS) ([]string, error) {
	var files []string

	err := fs.WalkDir(root, "content/posts", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			index := path.Join(name, "index.md")

			_, err := fs.Stat(root, index)
			if err == nil {
				files = append(files, index)
				return fs.SkipDir
			}

			return nil
		}

		if path.Ext(name) == ".md" && d.Name() != "_index.md" {
			files = append(files, name)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list posts: %w", err)
	}

	return files, nil
}
