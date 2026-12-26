package ui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/MacroPower/macropower.github.io/ssh/markdown"
)

// The colors of Atom One Dark.
const (
	ground = "#23272e"
	text   = "#abb2bf"
	blue   = "#61afef"
	green  = "#98c379"
	yellow = "#e5c07b"
	orange = "#d19a66"
	purple = "#c678dd"
	red    = "#e06c75"
	cyan   = "#56b6c2"

	// The grays, from dark to light.
	gray1 = "#545862"
	gray2 = "#565c64"
	gray3 = "#5c6370"
)

// reducer returns a function that replaces the colors of a drawn screen with
// those of [fewColors].
func reducer(p colorprofile.Profile) func(string) string {
	var pairs []string

	for hex, n := range fewColors[p] {
		r, g, b, _ := lipgloss.Color(hex).RGBA()
		pairs = append(pairs, fmt.Sprintf("8;2;%d;%d;%d", r>>8, g>>8, b>>8), fmt.Sprintf("8;5;%d", n))
	}

	// A replacer without pairs still reads the whole screen.
	if len(pairs) == 0 {
		return func(s string) string { return s }
	}

	return strings.NewReplacer(pairs...).Replace
}

// style is a [lipgloss.Style] that keeps the escape codes it puts around a
// text. Lipgloss works them out again for every text, and a screen has
// hundreds of texts.
type style struct {
	lipgloss.Style

	before, after string
}

func newStyle(st lipgloss.Style) style {
	const probe = "\x00" // in no escape code and no URL

	before, after, _ := strings.Cut(st.Render(probe), probe)

	return style{Style: st, before: before, after: after}
}

// Render returns s with the style.
func (st style) Render(s string) string {
	// Lipgloss styles each line on its own and replaces tabs.
	if strings.ContainsAny(s, "\n\r\t") {
		return st.Style.Render(s)
	}

	return st.before + s + st.after
}

func (st style) bold() style { return newStyle(st.Bold(true)) }

// link returns the style for a text that opens url.
func (st style) link(url string) style { return newStyle(st.Hyperlink(url)) }

func fg(c string) style { return newStyle(lipgloss.NewStyle().Foreground(lipgloss.Color(c))) }

func on(c string) style { return newStyle(fg(ground).Background(lipgloss.Color(c)).Bold(true)) }

var (
	// FewColors gives the colors for terminals without 24-bit color, where the
	// color that Bubble Tea picks loses its hue or takes the hue of another role.
	fewColors = map[colorprofile.Profile]map[string]int{
		colorprofile.ANSI256: {red: 168},
		colorprofile.ANSI:    {blue: 14, green: 10, yellow: 11, orange: 3, purple: 13, red: 9, cyan: 6},
	}

	palette = markdown.Palette{
		Text: text, Quote: text, Rule: gray1, Heading: red, Subheading: text, Link: cyan, Code: green,
		Comment: gray3, Keyword: purple, String: green, Number: orange, Func: blue, Tag: red,
	}

	// The style of each role that a piece of the screen has.
	sText   = fg(text)
	sStrong = fg(text).bold()
	sFaint  = fg(gray1)
	sLink   = fg(cyan)
	sError  = fg(red)

	sFocus = fg(blue)  // the frame of the panel that takes the keys
	sIdle  = fg(gray1) // the other frames

	sTitle = fg(blue).bold()   // the name of a panel, and the current section
	sScope = fg(purple).bold() // what a panel holds
	sKey   = fg(yellow).bold() // a key to press
	sValue = fg(green).bold()  // the facts in the header
	sSort  = fg(orange).bold() // the arrow of the sorted column

	sRow    = fg(blue)
	sCursor = on(blue)
	sBar    = fg(green)
	sPast   = fg(gray2)        // the bar of a finished role
	sGhost  = fg(gray3)        // the rest of a completion
	sDone   = sKey             // the part of a text that you have read
	sMatch  = on(yellow)       // a match of a search
	sCrumb  = on(green)        // a breadcrumb
	sHere   = on(yellow)       // the breadcrumb of this screen
	sFilter = on(blue)         // a filter in a title
	sNumber = fg(orange)       // a number in YAML
	sField  = fg(red)          // a field name in describe and YAML
	sPrompt = fg(green).bold() // the sign that opens a bar
)
