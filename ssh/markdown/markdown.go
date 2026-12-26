package markdown

import (
	"strings"

	"charm.land/glamour/v2"
	"github.com/charmbracelet/x/ansi"

	gansi "charm.land/glamour/v2/ansi"
)

// Palette holds hex colors such as "#rrggbb". An empty string keeps the
// foreground of the terminal.
type Palette struct {
	Text       string // body text and punctuation in code
	Quote      string // quoted text
	Rule       string // horizontal rules and the bar beside a quote
	Heading    string // headings of level 1 and 2
	Subheading string // deeper headings
	Link       string
	Code       string // inline code

	// The colors of code blocks.
	Comment, Keyword, String, Number, Func, Tag string
}

// Doc is rendered markdown.
type Doc struct {
	Lines    []string // styled
	Headings []Heading
	Images   []int // the line that each image of [Options] Image starts on
}

// Heading is a section heading.
type Heading struct {
	Text  string
	Level int // 1 to 6
	Line  int // the line of [Doc] that it starts on
}

// Options say how [Render] draws a document.
type Options struct {
	// WideDiagram returns the markdown to show in place of a diagram that
	// needs more than Room columns. When it is nil, [Render] cuts the diagram.
	WideDiagram func(columns int) string

	// Image returns the lines to show above a link to url that has a paragraph
	// of its own, or nothing when the link is all there is to show. When it is
	// nil, [Render] shows only links.
	Image func(url string) []string

	Palette Palette
	Width   int // the most columns of a line of text
	Room    int // the most columns of a line of a diagram
}

// Render renders src.
func Render(src string, o Options) Doc {
	var d Doc

	width, room, p := o.Width, o.Room, o.Palette
	blocks, defs := split(prepare(src, o))

	for _, b := range blocks {
		// Glamour cuts words that cross its right edge and does not indent a
		// wrapped list item. So it gets one long line for each paragraph, and
		// reflow wraps the result. Glamour also pads each line to its full
		// width, so each block gets only the width that its source needs.
		// Tables get the real width, because glamour wraps their cells.
		long := width
		for _, l := range b {
			if !tableStarts(b) {
				long = max(long, ansi.StringWidth(l)+8)
			}
		}

		x := reflow(glam(strings.Join(b, "\n")+"\n\n"+defs, long, p), width, room, p)
		if len(d.Lines) > 0 {
			d.Lines = append(d.Lines, "")
		}

		if m := loneLink.FindStringSubmatch(strings.Join(b, "\n")); m != nil && o.Image != nil {
			if img := o.Image(m[1]); len(img) > 0 {
				d.Images = append(d.Images, len(d.Lines))
				d.Lines = append(d.Lines, img...)
			}
		}

		for _, h := range x.Headings {
			h.Line += len(d.Lines)
			d.Headings = append(d.Headings, h)
		}

		d.Lines = append(d.Lines, x.Lines...)
	}

	return d
}

// Outline returns the headings of src without their lines.
func Outline(src string) []Heading {
	var hs []Heading

	fence := false
	for l := range strings.SplitSeq(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}

		text := strings.TrimLeft(l, "#")
		if n := len(l) - len(text); !fence && n > 0 && n <= 6 && strings.HasPrefix(text, " ") {
			text = strings.NewReplacer("`", "", "**", "").Replace(strings.TrimSpace(text))
			hs = append(hs, Heading{Text: text, Level: n})
		}
	}

	return hs
}

// glam renders src with glamour. A line of code that is wider than width ends
// in an ellipsis.
func glam(src string, width int, p Palette) Doc {
	r, err := glamour.NewTermRenderer(
		glamour.WithStyles(style(p)),
		glamour.WithWordWrap(width),
		glamour.WithHyperlinkMode(gansi.HyperlinkModeInline),
		glamour.WithInlineTableLinks(true),
		glamour.WithEmoji(),
		glamour.WithChromaFormatter("terminal16m"),
	)
	if err != nil {
		return Doc{Lines: []string{err.Error()}}
	}

	out, err := r.Render(src)
	if err != nil {
		return Doc{Lines: []string{err.Error()}}
	}

	d := Doc{Lines: strings.Split(strings.Trim(out, "\n"), "\n")}
	plain := make([]string, len(d.Lines))

	for i, l := range d.Lines {
		if ansi.StringWidth(l) > width {
			l = strings.TrimRight(ansi.Truncate(l, width, ellipsis), " ")
			d.Lines[i] = l
		}

		plain[i] = strings.TrimSpace(ansi.Strip(l))
	}

	d.Headings = locate(Outline(src), plain)

	return d
}

// locate sets the line of each heading that plain holds.
func locate(hs []Heading, plain []string) []Heading {
	var out []Heading

	// Markdown drops the underscores of emphasis but not those of a name.
	bare := func(s string) string { return strings.ReplaceAll(s, "_", "") }

	at := 0
	for _, h := range hs {
		for i := at; i < len(plain); i++ {
			got, want := bare(plain[i]), bare(h.Text)
			if got != "" && (got == want || len(got) > 12 && strings.HasPrefix(want, got)) {
				h.Line, at = i, i+1
				out = append(out, h)

				break
			}
		}
	}

	return out
}

func style(p Palette) gansi.StyleConfig {
	plain := func(c string) gansi.StylePrimitive {
		if c == "" {
			return gansi.StylePrimitive{}
		}

		return gansi.StylePrimitive{Color: &c}
	}
	bold := func(c string) gansi.StylePrimitive {
		s := plain(c)
		s.Bold = new(true)

		return s
	}
	block := func(s gansi.StylePrimitive) gansi.StyleBlock { return gansi.StyleBlock{StylePrimitive: s} }

	heading := bold(p.Heading)
	heading.BlockSuffix = "\n"
	rule := plain(p.Rule)
	rule.Format = "\n────────\n"
	link := plain(p.Link)
	link.Underline = new(true)

	return gansi.StyleConfig{
		Document: gansi.StyleBlock{StylePrimitive: plain(p.Text), Margin: new(uint(0))},
		BlockQuote: gansi.StyleBlock{
			StylePrimitive: plain(p.Quote), Indent: new(uint(1)), IndentToken: new(quoteBar),
		},
		List:    gansi.StyleList{LevelIndent: 2},
		Heading: block(heading),
		H3:      block(bold(p.Subheading)), H4: block(bold(p.Subheading)),
		H5: block(bold(p.Subheading)), H6: block(bold(p.Subheading)),
		Emph:           gansi.StylePrimitive{Italic: new(true)},
		Strong:         gansi.StylePrimitive{Bold: new(true)},
		Strikethrough:  gansi.StylePrimitive{CrossedOut: new(true)},
		HorizontalRule: rule,
		Item:           gansi.StylePrimitive{BlockPrefix: "• "},
		Enumeration:    gansi.StylePrimitive{BlockPrefix: ". "},
		Task:           gansi.StyleTask{Ticked: "[x] ", Unticked: "[ ] "},
		Link:           link,
		LinkText:       plain(p.Link),
		Image:          plain(p.Link),
		ImageText:      plain(p.Text),
		Code:           block(plain(p.Code)),
		CodeBlock: gansi.StyleCodeBlock{
			StyleBlock: gansi.StyleBlock{StylePrimitive: plain(p.Text), Margin: new(uint(2))},
			Chroma: &gansi.Chroma{
				Text: plain(p.Text), Comment: plain(p.Comment), CommentPreproc: plain(p.Comment),
				Keyword: plain(p.Keyword), KeywordReserved: plain(p.Keyword), KeywordNamespace: plain(p.Keyword),
				KeywordType: plain(p.Keyword), Operator: plain(p.Text), Punctuation: plain(p.Text),
				Name: plain(p.Text), NameBuiltin: plain(p.Func), NameTag: plain(p.Tag), NameAttribute: plain(p.Tag),
				NameClass: plain(p.Func), NameFunction: plain(p.Func), NameConstant: plain(p.Number),
				NameDecorator: plain(p.Func), LiteralNumber: plain(p.Number), LiteralDate: plain(p.Number),
				LiteralString: plain(p.String), LiteralStringEscape: plain(p.Number),
				GenericDeleted: plain(p.Tag), GenericInserted: plain(p.String),
				GenericStrong: bold(p.Text), GenericSubheading: plain(p.Comment),
			},
		},
	}
}
