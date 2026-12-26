package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPostsRead(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		keys []string
		want int
	}{
		"start":             {},
		"list":              {keys: []string{"1"}},
		"described":         {keys: []string{"1", "d", "y"}},
		"cv":                {keys: []string{"3", "enter"}},
		"one post":          {keys: shortPost, want: 1},
		"same post again":   {keys: []string{"1", "enter", "esc", "enter", "1", "enter"}, want: 1},
		"two posts":         {keys: []string{"1", "enter", "esc", "down", "enter"}, want: 2},
		"post, then a view": {keys: []string{"1", "enter", "2"}, want: 1},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, tc.keys...)
			assert.Equal(t, tc.want, m.PostsRead())
		})
	}
}
