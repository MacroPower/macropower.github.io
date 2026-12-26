package content

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

var (
	errShortcode = errors.New("ssh/content/clean.go does not convert the shortcode")

	shortcode = regexp.MustCompile(`(?s)\{\{([<%])\s*(.*?)\s*([%>])\}\}`)
	highlight = regexp.MustCompile(
		`(?s)\{\{[<%]\s*highlight\s+(\S+)[^\n]*?[>%]\}\}\n?(.*?)\n?\{\{[<%]\s*/highlight\s*[>%]\}\}`,
	)
	shortcodeParam = regexp.MustCompile("(\\w+)=(\"[^\"]*\"|`[^`]*`|\\S+)")

	htmlHidden = regexp.MustCompile(`(?is)<!--.*?-->|<script\b.*?</script>|<style\b.*?</style>`)
	htmlImage  = regexp.MustCompile(`(?is)<img\s[^<>]*>`)
	htmlAttr   = regexp.MustCompile(`(?is)\b(src|alt)\s*=\s*(?:"([^"]*)"|'([^']*)')`)
	htmlLink   = regexp.MustCompile(`(?is)<a\s[^<>]*?\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')[^<>]*>(.*?)</a>`)
	htmlBreak  = regexp.MustCompile(`(?i)<br\s*/?>`)
	htmlTag    = regexp.MustCompile(`(?s)</?[a-zA-Z][a-zA-Z0-9-]*(?:\s[^<>]*)?/?>`)

	linkedImage = regexp.MustCompile(`\[!\[([^\]]*)\]\([^)]*\)\]\(`)
	image       = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)[^)]*\)`)
	linkTarget  = regexp.MustCompile(`\]\(([^)\s]+)`)
	linkDef     = regexp.MustCompile(`(?m)^( {0,3}\[[^\]^][^\]]*\]:[ \t]*<?)([^\s<>]+)`)

	blockAttrs   = regexp.MustCompile(`(?m)^\{(?:[.#][\w-]|[\w-]+=)[^}]*\}[ \t]*$`)
	headingAttrs = regexp.MustCompile(`(?m)^(#{1,6} .*?)[ \t]*\{[.#][^}]*\}[ \t]*$`)
)

// cleanBody turns the markdown of the post at the URL post into markdown that
// a terminal can show. It converts shortcodes everywhere, as Hugo does, and
// changes everything else only outside code. It returns an error for a shortcode
// that it cannot convert, because the terminal would show a post with a part
// missing.
func cleanBody(s string, post *url.URL) (string, error) {
	absolute := func(ref string) string {
		u, err := url.Parse(ref)
		if err != nil || u.IsAbs() {
			return ref
		}

		return post.ResolveReference(u).String()
	}

	s = highlight.ReplaceAllStringFunc(s, func(m string) string {
		g := highlight.FindStringSubmatch(m)
		return "```" + strings.Trim(g[1], "\"`") + "\n" + g[2] + "\n```"
	})

	var unknown error

	s = shortcode.ReplaceAllStringFunc(s, func(tag string) string {
		md, err := convertShortcode(tag)
		if unknown == nil {
			unknown = err
		}

		return md
	})
	if unknown != nil {
		return "", unknown
	}

	s = replaceOutsideCode(s, htmlHidden, func([]string) string { return "" })
	s = replaceOutsideCode(s, htmlImage, func(m []string) string {
		attrs := map[string]string{}
		for _, a := range htmlAttr.FindAllStringSubmatch(m[0], -1) {
			attrs[strings.ToLower(a[1])] = a[2] + a[3]
		}

		return markdownImage(attrs["alt"], attrs["src"])
	})
	s = replaceOutsideCode(s, htmlLink, func(m []string) string {
		if strings.TrimSpace(m[3]) == "" {
			return ""
		}

		return "[" + m[3] + "](" + m[1] + m[2] + ")"
	})
	s = replaceOutsideCode(s, htmlBreak, func([]string) string { return " " })
	s = replaceOutsideCode(s, htmlTag, func([]string) string { return "" })
	s = replaceOutsideCode(s, linkedImage, func(m []string) string { return "[" + imageLabel(m[1]) + "](" })
	s = replaceOutsideCode(s, image, func(m []string) string {
		return "[" + imageLabel(m[1]) + "](" + m[2] + ")"
	})
	s = replaceOutsideCode(s, linkTarget, func(m []string) string { return "](" + absolute(m[1]) })
	s = replaceOutsideCode(s, linkDef, func(m []string) string { return m[1] + absolute(m[2]) })
	s = replaceOutsideCode(s, blockAttrs, func([]string) string { return "" })
	s = replaceOutsideCode(s, headingAttrs, func(m []string) string { return m[1] })

	return strings.TrimSpace(s), nil
}

func imageLabel(alt string) string {
	if alt == "" {
		return "View image"
	}

	return "View image: " + alt
}

func markdownImage(alt, src string) string {
	if src == "" {
		return ""
	}

	return "![" + alt + "](" + src + ")"
}

// convertShortcode returns markdown for a youtube or figure tag, the literal
// tag for a commented one, and an error for any other tag.
func convertShortcode(tag string) (string, error) {
	m := shortcode.FindStringSubmatch(tag)
	inner := m[2]
	if c, ok := strings.CutPrefix(inner, "/*"); ok {
		return "{{" + m[1] + strings.TrimSuffix(c, "*/") + m[3] + "}}", nil
	}

	name, args, _ := strings.Cut(inner, " ")
	args = strings.TrimSpace(strings.TrimSuffix(args, "/"))
	params := map[string]string{}

	for _, p := range shortcodeParam.FindAllStringSubmatch(args, -1) {
		params[p[1]] = strings.Trim(p[2], "\"`")
	}

	switch name {
	case "youtube":
		id := params["id"]
		if len(params) == 0 {
			id = strings.Trim(args, "\"`")
		}

		return "[Watch the video on YouTube](https://www.youtube.com/watch?v=" + id + ")", nil

	case "figure":
		alt := params["alt"]
		if alt == "" {
			alt = params["caption"]
		}

		return markdownImage(alt, params["src"]), nil
	}

	return "", fmt.Errorf("%w %q", errShortcode, name)
}

// replaceOutsideCode replaces each match of re that does not start in a code
// block or a code span. The function repl receives the match and its groups.
func replaceOutsideCode(s string, re *regexp.Regexp, repl func([]string) string) string {
	matches := re.FindAllStringSubmatchIndex(s, -1)
	if matches == nil {
		return s
	}

	code := codeRanges([]byte(s))

	var b strings.Builder

	last := 0

	for _, m := range matches {
		if code.contain(m[0]) {
			continue
		}

		groups := make([]string, len(m)/2)
		for i := range groups {
			if m[2*i] >= 0 {
				groups[i] = s[m[2*i]:m[2*i+1]]
			}
		}

		b.WriteString(s[last:m[0]])
		b.WriteString(repl(groups))

		last = m[1]
	}

	b.WriteString(s[last:])

	return b.String()
}

// countWords counts the words that a reader sees in the markdown src. The
// marks of headings, lists, and tables are not words.
func countWords(src []byte) int {
	var b strings.Builder

	doc := goldmark.New(goldmark.WithExtensions(extension.GFM)).Parser().Parse(text.NewReader(src))

	//nolint:errcheck // The visitor never returns an error, so Walk returns none.
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if n.Type() == ast.TypeBlock {
			b.WriteByte('\n')
		}

		if !entering {
			return ast.WalkContinue, nil
		}

		switch n := n.(type) {
		case *ast.Text:
			b.Write(n.Segment.Value(src))

			if n.SoftLineBreak() || n.HardLineBreak() {
				b.WriteByte('\n')
			}

		case *ast.AutoLink:
			b.Write(n.Label(src))
		case *ast.CodeBlock, *ast.FencedCodeBlock:
			b.Write(n.Lines().Value(src))
		}

		return ast.WalkContinue, nil
	})

	return len(strings.Fields(b.String()))
}

type segments []text.Segment

func (s segments) contain(pos int) bool {
	for _, r := range s {
		if r.Start <= pos && pos < r.Stop {
			return true
		}
	}

	return false
}

// codeRanges returns the parts of the markdown src that are code.
func codeRanges(src []byte) segments {
	var out segments

	//nolint:errcheck // The visitor never returns an error, so Walk returns none.
	_ = ast.Walk(
		goldmark.DefaultParser().Parse(text.NewReader(src)),
		func(n ast.Node, entering bool) (ast.WalkStatus, error) {
			if !entering {
				return ast.WalkContinue, nil
			}

			switch n.Kind() {
			case ast.KindCodeBlock, ast.KindFencedCodeBlock:
				out = append(out, n.Lines().Sliced(0, n.Lines().Len())...)
			case ast.KindCodeSpan:
				for c := n.FirstChild(); c != nil; c = c.NextSibling() {
					if t, ok := c.(*ast.Text); ok {
						out = append(out, t.Segment)
					}
				}
			}

			return ast.WalkContinue, nil
		},
	)

	return out
}
