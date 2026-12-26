package content

import (
	"io/fs"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const hugoTOML = `
baseURL = "https://example.com"
[permalinks]
  posts = "/posts/:year/:month/:title/"
[params.author]
  name = "Jacob Colvin"
  email = "me@example.com"
  jobTitle = "Engineer"
  focus = "Platforms"
[[params.social]]
  name = "stackoverflow"
  short = "so"
  url = "https://www.stackoverflow.com/users/1/"
`

const cvYAML = `
about: I build platforms.
company: {name: Kroger, location: Remote, dates: May 2016 to Current}
roles:
  - {title: Lead, start: March 2025, end: Current, bullets: [Led]}
  - {title: Senior, start: April 2021, end: February 2025, bullets: [Built]}
education: {degree: B.S., school: UC, start: August 2015, end: April 2020, bullets: [Summa]}
projects:
  - {name: kat, stars: 3, repo: MacroPower/kat, bullets: [TUI]}
`

// site returns a small valid site with the files in extra added or replaced.
func site(extra map[string]string) fstest.MapFS {
	files := map[string]string{
		"hugo.toml":                hugoTOML,
		"data/cv.yaml":             cvYAML,
		"data/projects.yaml":       "- {name: a, stars: 1, updated: \"2026-01-02\"}\n- {name: b, stars: 9, updated: \"2026-01-03\"}\n",
		"data/sponsors.yaml":       "- {name: Ann, url: https://github.com/ann}\n",
		cvFile:                     "%PDF",
		"content/posts/_index.md":  "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/first.md":   post(`title = "First"`, `date = "2023-01-05"`),
		"content/posts/_notes.txt": "not a post",
	}
	maps.Copy(files, extra)

	out := fstest.MapFS{}
	for name, body := range files {
		out[name] = &fstest.MapFile{Data: []byte(body)}
	}

	return out
}

func post(lines ...string) string {
	return "+++\n" + strings.Join(lines, "\n") + "\n+++\n\nHello there.\n"
}

func TestLoad(t *testing.T) {
	t.Parallel()

	s, err := Load(site(nil))
	require.NoError(t, err)
	assert.Equal(t, "Jacob Colvin", s.Name)
	assert.Equal(t, "Engineer", s.JobTitle)
	assert.Equal(t, "Platforms", s.Focus)
	assert.Equal(t, "me@example.com", s.Email)
	assert.Equal(t, "example.com", s.Host)
	require.Len(t, s.Socials, 1)
	assert.Equal(t, "so", s.Socials[0].Short)
	assert.Equal(t, "stackoverflow.com/users/1", s.Socials[0].Display())
	assert.Equal(t, []string{"b", "a"}, []string{s.Projects[0].Name, s.Projects[1].Name})
	assert.Equal(t, time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), s.Projects[0].UpdatedAt())
	assert.Equal(t, "Ann", s.Sponsors[0].Name)
	assert.Equal(t, time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC), s.CV.Roles[0].StartAt())
	assert.True(t, s.CV.Roles[0].EndAt().IsZero())
	assert.Equal(t, time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC), s.CV.Roles[1].EndAt())

	assert.Equal(t, "%PDF", string(s.CVPDF))

	require.Len(t, s.Posts, 1)

	p := s.Posts[0]
	assert.Equal(t, "first", p.Slug)
	assert.Equal(t, "https://example.com/posts/2023/01/first/", p.URL)
	assert.Equal(t, "Hello there.", p.Body)
	assert.Equal(t, 2, p.Words)
	assert.Equal(t, 1, p.Minutes())
}

func TestLoadPosts(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tcs := map[string]struct {
		files map[string]string
		want  []string // slugs, newest first
	}{
		"newest first": {
			files: map[string]string{
				"content/posts/old.md": post(`title = "Old"`, `date = "2020-01-05"`),
				"content/posts/new.md": post(`title = "New"`, `date = "2026-01-05"`),
			},
			want: []string{"new", "first", "old"},
		},
		"draft": {
			files: map[string]string{"content/posts/x.md": post(`title = "X"`, `date = "2024-01-05"`, `draft = true`)},
			want:  []string{"first"},
		},
		"draft without a date": {
			files: map[string]string{"content/posts/x.md": post(`title = "X"`, `draft = true`)},
			want:  []string{"first"},
		},
		"future": {
			files: map[string]string{
				"content/posts/x.md": post(`title = "X"`, `date = "2026-06-16"`),
				"content/posts/y.md": post(`title = "Y"`, `date = "2026-06-15"`),
				"content/posts/z.md": post(`title = "Z"`, `date = "2026-06-15T13:00:00Z"`),
			},
			want: []string{"y", "first"},
		},
		"publish date overrides date": {
			files: map[string]string{
				"content/posts/x.md": post(`title = "X"`, `date = "2024-01-05"`, `publishDate = "2027-01-01"`),
				"content/posts/y.md": post(`title = "Y"`, `date = "2027-01-05"`, `publishDate = "2024-01-01"`),
			},
			want: []string{"y", "first"},
		},
		"expired": {
			files: map[string]string{
				"content/posts/x.md": post(`title = "X"`, `date = "2024-01-05"`, `expiryDate = "2025-01-01"`),
				"content/posts/y.md": post(`title = "Y"`, `date = "2024-01-05"`, `expiryDate = "2027-01-01"`),
			},
			want: []string{"y", "first"},
		},
		"build options": {
			files: map[string]string{
				"content/posts/v.md": post(`title = "V"`, `date = "2024-01-05"`, "[build]", `render = "never"`),
				"content/posts/w.md": post(`title = "W"`, `date = "2024-01-05"`, "[build]", `render = "link"`),
				"content/posts/x.md": post(`title = "X"`, `date = "2024-01-05"`, "[build]", `list = "never"`),
				"content/posts/y.md": post(`title = "Y"`, `date = "2024-01-05"`, "[build]", "render = false"),
				"content/posts/z.md": post(
					`title = "Z"`,
					`date = "2024-01-05"`,
					"[build]",
					`render = "always"`,
					"list = true",
				),
			},
			want: []string{"z", "first"},
		},
		"page bundle": {
			files: map[string]string{
				"content/posts/bundle/index.md":  post(`title = "Bundle"`, `date = "2024-01-05"`),
				"content/posts/bundle/notes.md":  "a resource without front matter",
				"content/posts/bundle/image.png": "png",
			},
			want: []string{"bundle", "first"},
		},
		"directory": {
			files: map[string]string{"content/posts/2024/x.md": post(`title = "X"`, `date = "2024-01-05"`)},
			want:  []string{"x", "first"},
		},
		"slug front matter": {
			files: map[string]string{
				"content/posts/x.md": post(`title = "X"`, `date = "2024-01-05"`, `slug = "short"`),
			},
			want: []string{"short", "first"},
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := load(site(tc.files), now)
			require.NoError(t, err)

			var got []string

			for _, p := range s.Posts {
				got = append(got, p.Slug)
			}

			assert.Equal(t, tc.want, got)
		})
	}
}

func TestLoadFrontMatter(t *testing.T) {
	t.Parallel()

	day := time.Date(2024, 1, 5, 0, 0, 0, 0, time.UTC)
	tcs := map[string]struct {
		body string
		want time.Time
	}{
		"string date": {body: post(`title = "X"`, `date = "2024-01-05"`), want: day},
		"TOML date":   {body: post(`title = "X"`, `date = 2024-01-05`), want: day},
		"string time": {
			body: post(`title = "X"`, `date = "2024-01-05T03:04:05"`),
			want: day.Add(3*time.Hour + 4*time.Minute + 5*time.Second),
		},
		"TOML local time":     {body: post(`title = "X"`, `date = 2024-01-05T03:00:00`), want: day.Add(3 * time.Hour)},
		"TOML time with zone": {body: post(`title = "X"`, `date = 2024-01-05T03:00:00+03:00`), want: day},
		"publish date only":   {body: post(`title = "X"`, `publishDate = "2024-01-05"`), want: day},
		"CRLF": {
			body: strings.ReplaceAll(post(`title = "X"`, `date = "2024-01-05"`), "\n", "\r\n"),
			want: day,
		},
		"fence in a value": {body: post(`title = "X"`, `date = "2024-01-05"`, `description = "a +++"`), want: day},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := Load(site(map[string]string{"content/posts/x.md": tc.body}))
			require.NoError(t, err)
			require.Len(t, s.Posts, 2)
			assert.True(t, tc.want.Equal(s.Posts[0].Date), "got %s", s.Posts[0].Date)
			assert.Equal(t, "Hello there.", s.Posts[0].Body)
			assert.Equal(t, "https://example.com/posts/2024/01/x/", s.Posts[0].URL)
		})
	}
}

func TestLoadBaseURL(t *testing.T) {
	t.Parallel()

	s, err := Load(site(map[string]string{
		"hugo.toml":            strings.Replace(hugoTOML, "https://example.com", "http://example.org:8080/blog/", 1),
		"content/posts/url.md": post(`title = "X"`, `date = "2024-01-05"`, `url = "/custom/"`),
	}))
	require.NoError(t, err)
	assert.Equal(t, "example.org:8080", s.Host)
	assert.Equal(t, "http://example.org:8080/blog/custom/", s.Posts[0].URL)
	assert.Equal(t, "http://example.org:8080/blog/posts/2023/01/first/", s.Posts[1].URL)
}

func TestLoadFrontMatterURL(t *testing.T) {
	t.Parallel()

	for path, want := range map[string]string{
		"custom/x": "custom/x/", "/custom/x/": "custom/x/", "/custom/x.html": "custom/x.html",
	} {
		s, err := Load(site(map[string]string{
			"content/posts/url.md": post(`title = "X"`, `date = "2024-01-05"`, "url = "+strconv.Quote(path)),
		}))
		require.NoError(t, err)
		assert.Equal(t, "https://example.com/"+want, s.Posts[0].URL)
	}
}

func TestLoadErrors(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		name string // file to replace, also named by the error
		body string
		err  string
	}{
		"invalid config":   {name: "hugo.toml", body: "=", err: "toml"},
		"relative baseURL": {name: "hugo.toml", body: `baseURL = "/"`, err: "has no host"},
		"other permalink": {
			name: "hugo.toml",
			body: strings.Replace(hugoTOML, ":title", ":slug", 1),
			err:  "permalinks.posts",
		},
		"no permalink":         {name: "hugo.toml", body: `baseURL = "https://example.com"`, err: "permalinks.posts"},
		"invalid projects":     {name: "data/projects.yaml", body: "a: b", err: "unmarshal"},
		"project without date": {name: "data/projects.yaml", body: "- {name: kat}", err: "kat: updated"},
		"invalid sponsors":     {name: "data/sponsors.yaml", body: "a: b", err: "unmarshal"},
		"invalid CV":           {name: "data/cv.yaml", body: "[]", err: "unmarshal"},
		"role start": {
			name: "data/cv.yaml",
			body: strings.Replace(cvYAML, "March 2025", "2025", 1),
			err:  "Lead: start",
		},
		"role end": {
			name: "data/cv.yaml",
			body: strings.Replace(cvYAML, "February 2025", "now", 1),
			err:  "Senior: end",
		},
		"education end": {
			name: "data/cv.yaml",
			body: strings.Replace(cvYAML, "April 2020", "", 1),
			err:  "B.S.: end",
		},
		"post without fence": {name: "content/posts/x.md", body: "Hello.", err: "no TOML front matter"},
		"post without end": {
			name: "content/posts/x.md",
			body: "+++\ntitle = \"X\"\n",
			err:  "no TOML front matter",
		},
		"invalid front matter": {name: "content/posts/x.md", body: post("title"), err: "front matter"},
		"post without title":   {name: "content/posts/x.md", body: post(`date = "2024-01-05"`), err: "no title"},
		"post without date":    {name: "content/posts/x.md", body: post(`title = "X"`), err: "no date"},
		"post with odd date": {
			name: "content/posts/x.md",
			body: post(`title = "X"`, `date = "Jan 5"`),
			err:  "Jan 5 is not a date",
		},
		"draft with odd date": {
			name: "content/posts/x.md",
			body: post(`title = "X"`, `draft = true`, `date = 5`),
			err:  "5 is not a date",
		},
		"unknown shortcode": {
			name: "content/posts/x.md",
			body: post(`title = "X"`, `date = "2024-01-05"`) + "{{< gist a b >}}",
			err:  `"gist"`,
		},
		"bundle without fences": {name: "content/posts/x/index.md", body: "Hello.", err: "no TOML front matter"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := Load(site(map[string]string{tc.name: tc.body}))
			require.ErrorContains(t, err, tc.err)
			assert.ErrorContains(t, err, tc.name)
		})
	}
}

func TestLoadMissingFiles(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"data/projects.yaml", "data/sponsors.yaml", "data/cv.yaml", cvFile} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := site(nil)
			delete(root, name)

			_, err := Load(root)
			require.ErrorIs(t, err, fs.ErrNotExist)
			assert.ErrorContains(t, err, name)
		})
	}

	_, err := Load(fstest.MapFS{})
	require.ErrorIs(t, err, ErrNoSite)
	assert.ErrorContains(t, err, "hugo.toml")
}

// The expected URLs come from a build with Hugo 0.172.3.
func TestMentions(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		body string
		want bool
	}{
		"in a link":           {"see [it](https://a.io/kat) now", true},
		"at the end":          {"https://a.io/kat", true},
		"only a longer URL":   {"https://a.io/kat-extra", false},
		"after a longer URL":  {"https://a.io/kat-extra https://a.io/kat/", true},
		"without the address": {"kat", false},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, err := Load(site(map[string]string{
				"data/projects.yaml":     "- {name: kat, url: https://a.io/Kat, updated: \"2026-01-02\"}\n",
				"content/posts/first.md": post(`title = "First"`, `slug = "one"`, `date = "2023-01-05"`) + tc.body,
			}))
			require.NoError(t, err)

			var want []string

			if tc.want {
				want = []string{"one"}
			}

			assert.Equal(t, want, s.Projects[0].MentionedIn)
		})
	}
}

func TestPostURL(t *testing.T) {
	t.Parallel()

	tcs := map[string]string{
		"Nix Everything":                      "nix-everything",
		"HTB Challenge - Reversing - Baby RE": "htb-challenge-reversing-baby-re",
		"Rickroll your friends (or enemies)":  "rickroll-your-friends-or-enemies",
		"Introducing kat: A TUI":              "introducing-kat-a-tui",
		"C# & C++, in 100% Go!":               "c-c-in-100-go",
		"CI/CD and A\\B":                      "ci-cd-and-a-b",
		"Café \u2013 déjà vu":                 "caf%C3%A9-d%C3%A9j%C3%A0-vu",
		"Go 1.27: what's new?":                "go-1.27-whats-new",
		"  A  --  B -C ":                      "a--b-c",
		"snake_case ~ me@home":                "snake_case-~-me@home",
		"日本語 タイトル":                            "%E6%97%A5%E6%9C%AC%E8%AA%9E-%E3%82%BF%E3%82%A4%E3%83%88%E3%83%AB",
		"100%25 sure":                         "100-sure",
		"a % b":                               "a-b",
		"İstanbul":                            "istanbul",
		"x+y=z, [w] {v}":                      "x-yz-w-v",
		"tab\tand\u00a0nbsp":                  "tab-and-nbsp",
		"trailing.":                           "trailing.",
		"-lead":                               "-lead",
		"\"Quoted\" & 'single'":               "quoted-single",
		"...dots":                             "...dots",
		"a#b/c":                               "ab-c",
	}
	for title, want := range tcs {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			s, err := Load(site(map[string]string{
				"content/posts/x.md": post("title = "+strconv.Quote(title), "date = 2024-03-05"),
			}))
			require.NoError(t, err)
			assert.Equal(t, "https://example.com/posts/2024/03/"+want+"/", s.Posts[0].URL)
		})
	}
}

// TestLoadRepository loads the real site, so a change to its content that the
// app cannot show fails here.
func TestLoadRepository(t *testing.T) {
	t.Parallel()

	s, err := Load(os.DirFS("../.."))
	require.NoError(t, err)
	assert.Equal(t, "jacobcolvin.com", s.Host)
	assert.NotEmpty(t, s.Name)
	assert.NotEmpty(t, s.Socials)
	assert.NotEmpty(t, s.Projects)
	assert.NotEmpty(t, s.Sponsors)
	assert.NotEmpty(t, s.CV.About)
	assert.NotEmpty(t, s.CV.Roles)
	assert.NotEmpty(t, s.CV.Projects)
	require.NotEmpty(t, s.Posts)

	for _, p := range s.Posts {
		assert.NotEmpty(t, p.Body, p.Slug)
		assert.NotContains(t, p.Body, "{{<", p.Slug)
		assert.NotContains(t, p.Body, "](/", p.Slug)
	}
}
