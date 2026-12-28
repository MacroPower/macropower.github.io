package ui

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

// A restart must not give the visitors more plays or pictures, because each one
// costs traffic.
func TestLimitsAfterARestart(t *testing.T) {
	t.Parallel()

	now := time.Now()
	left := func(l *rate.Limiter, at time.Time) int {
		n := 0
		for l.AllowN(at, 1) {
			n++
		}

		return n
	}

	limits := map[string]struct {
		create func() *rate.Limiter
		every  time.Duration
		burst  int
	}{
		"clip": {create: newEncores, every: encoreEvery, burst: encoreBurst},
		"pictures": {
			create: func() *rate.Limiter { return newGallery().turns },
			every:  pictureEvery,
			burst:  pictureBurst,
		},
	}
	for name, limit := range limits {
		tcs := map[string]struct {
			spent   int
			stopped time.Duration
			want    int
		}{
			"nothing spent":       {want: limit.burst},
			"some spent":          {spent: 2, want: limit.burst - 2},
			"all spent":           {spent: limit.burst, want: 0},
			"a refill":            {spent: limit.burst, stopped: 2 * limit.every, want: 2},
			"a part of a refill":  {spent: limit.burst, stopped: limit.every - time.Second, want: 0},
			"more than one night": {spent: limit.burst, stopped: 24 * time.Hour, want: limit.burst},
		}
		for stop, tc := range tcs {
			t.Run(name+"/"+stop, func(t *testing.T) {
				t.Parallel()

				old := limit.create()
				require.True(t, old.AllowN(now, tc.spent))

				start := now.Add(tc.stopped)
				l := limit.create()
				spendUntil(l, fullAt(old, now), start)
				assert.Equal(t, tc.want, left(l, start))
			})
		}

		// A wrong clock delays the next use by at most one interval.
		l := limit.create()
		spendUntil(l, now.Add(1000*time.Hour), now)
		assert.Equal(t, 0, left(l, now), name)
		assert.Equal(t, 1, left(l, now.Add(limit.every)), name)
	}
}

func TestAppRestore(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	spend := map[string]func(*App){
		"clip":     func(a *App) { a.encores.AllowN(time.Now(), encoreBurst) },
		"pictures": func(a *App) { a.gallery.turns.AllowN(time.Now(), pictureBurst) },
	}
	for name, use := range spend {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			old := New(site)
			use(old)

			app := New(site)
			require.NoError(t, app.Restore(old.State()))
			assert.Equal(t, name != "clip", app.encores.Allow())
			assert.Equal(t, name != "pictures", app.gallery.take())
		})
	}

	app := New(site)
	require.Error(t, app.Restore(`{"clip":"9999-01-01T00:00:00Z","pictures":"tomorrow"}`))
	assert.True(t, app.encores.Allow())
	assert.True(t, app.gallery.take())
}
