package server

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestFarewell(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		user  string
		took  time.Duration
		posts int
		want  string // the text before the command
	}{
		"posts": {
			user:  "jane",
			took:  12*time.Minute + 50*time.Second,
			posts: 3,
			want:  ", jane. 12m, 3 posts read",
		},
		"one post":             {user: "jane", took: 59 * time.Minute, posts: 1, want: ", jane. 59m, 1 post read"},
		"no posts":             {user: "jane", took: time.Minute, want: ", jane. 1m"},
		"no name":              {took: 59900 * time.Millisecond, want: ". 59s"},
		"name without a width": {user: "\u200d", took: time.Millisecond, want: ". 1s"},
		"hours":                {user: "jane", took: 2 * time.Hour, want: ", jane. 2h"},
		"hours and minutes":    {user: "jane", took: 65 * time.Minute, want: ", jane. 1h 5m"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, "Thanks for visiting"+tc.want+". Come back any time: ssh tui.jacobcolvin.com",
				farewell(tc.user, tc.took, tc.posts))
		})
	}
}
