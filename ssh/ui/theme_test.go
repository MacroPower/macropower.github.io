package ui

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	tea "charm.land/bubbletea/v2"
)

// A color that turns gray or takes the place of another one loses its meaning.
func TestFewColors(t *testing.T) {
	t.Parallel()

	for _, p := range []colorprofile.Profile{colorprofile.ANSI256, colorprofile.ANSI} {
		t.Run(p.String(), func(t *testing.T) {
			t.Parallel()

			seen := map[ansi.IndexedColor]string{}
			for _, hex := range []string{blue, green, yellow, orange, purple, red, cyan} {
				n, ok := fewColors[p][hex]
				if !ok {
					c, isIndex := p.Convert(lipgloss.Color(hex)).(ansi.IndexedColor)
					assert.True(t, isIndex)

					n = int(c)
				}

				assert.Less(t, n, 232, "%s is gray", hex)
				assert.NotContains(t, []int{0, 7, 8, 15}, n, "%s is gray", hex)
				assert.Empty(t, seen[ansi.IndexedColor(n)], "%s looks like another color", hex)

				seen[ansi.IndexedColor(n)] = hex
			}
		})
	}
}

func TestColorProfile(t *testing.T) {
	t.Parallel()

	const (
		full = "38;2;224;108;117"
		few  = "38;5;168"
	)

	m := start(t, 120, 36)
	press(m, "1", "enter", "space")
	assert.Contains(t, m.View().Content, full)

	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI256})
	assert.Contains(t, m.View().Content, few)
	assert.NotContains(t, m.View().Content, full)

	m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	assert.Contains(t, m.View().Content, full)
	assert.NotContains(t, m.View().Content, few)
}

// Styles must render as Lipgloss does, also for the texts that they hand over.
func TestStyleRender(t *testing.T) {
	t.Parallel()

	for name, st := range map[string]style{
		"color": sText, "bold": sStrong, "background": sCursor, "link": sLink.link("https://example.com/x"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, s := range []string{"", " ", "x", "a b", "日本", "one\ntwo", "a\tb", "a\r\nb"} {
				assert.Equal(t, st.Style.Render(s), st.Render(s), "%q", s)
			}
		})
	}
}
