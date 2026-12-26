package ui

import (
	"testing"

	"github.com/stretchr/testify/require"

	tea "charm.land/bubbletea/v2"
)

// BenchmarkKey measures one step of a held arrow key: the update and the draw.
func BenchmarkKey(b *testing.B) {
	site, err := loadSite()
	require.NoError(b, err)

	screens := map[string][]string{
		"home":     nil,
		"posts":    {"1"},
		"projects": {"2"},
		"post":     shortPost,
		"help":     {"?"},
	}
	for name, keys := range screens {
		for _, size := range []tea.WindowSizeMsg{{Width: 120, Height: 36}, {Width: 220, Height: 60}} {
			b.Run(name+"/"+sizeName(size), func(b *testing.B) {
				m := newModel(site, newLibrary(), today)
				m.Update(size)
				press(m, keys...)
				b.ReportAllocs()

				for i := 0; b.Loop(); i++ {
					k := "down"
					if i%20 >= 10 {
						k = "up"
					}

					press(m, k)
					m.View()
				}
			})
		}
	}
}

func sizeName(s tea.WindowSizeMsg) string {
	if s.Width > 200 {
		return "large"
	}

	return "normal"
}
