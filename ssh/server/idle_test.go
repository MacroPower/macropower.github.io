package server

import (
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"

	uv "github.com/charmbracelet/ultraviolet"
)

func TestIdleTimer(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		idle   time.Duration
		notice time.Duration
	}{
		"default": {idle: 30 * time.Minute, notice: time.Minute},
		"short":   {idle: 40 * time.Second, notice: 20 * time.Second},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				warnings := make(chan time.Duration, 10) // what is left at each warning
				ended := make(chan struct{}, 1)
				timer := newIdleTimer(tc.idle,
					func(left time.Duration) { warnings <- left },
					func() { ended <- struct{}{} },
				)
				pass := func(d time.Duration) {
					time.Sleep(d)
					synctest.Wait()
				}

				pass(tc.idle - tc.notice - 1)
				assert.Empty(t, warnings)
				pass(1)
				assert.Len(t, warnings, 1)
				assert.Equal(t, tc.notice, <-warnings)

				// Input after the warning starts the time again.
				pass(tc.notice - 1)
				timer.reset()
				pass(tc.idle - tc.notice - 1)
				assert.Empty(t, warnings)
				pass(1)
				assert.Len(t, warnings, 1)
				assert.Equal(t, tc.notice, <-warnings)
				pass(tc.notice - 1)
				assert.Empty(t, ended)
				pass(1)
				assert.Len(t, ended, 1)
			})
		})
	}

	t.Run("stops", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			calls := make(chan struct{}, 2)
			call := func() { calls <- struct{}{} }
			timer := newIdleTimer(time.Minute, func(time.Duration) { call() }, call)
			timer.stop()
			timer.reset() // as input after the end of the session does
			time.Sleep(time.Hour)
			synctest.Wait()
			assert.Empty(t, calls)
		})
	})
}

func TestIsActivity(t *testing.T) {
	t.Parallel()

	tcs := map[string]struct {
		input string
		want  bool
	}{
		"letter":              {input: "x", want: true},
		"arrow":               {input: "\x1b[A", want: true},
		"key release":         {input: "\x1b[97;1:3u", want: true},
		"click":               {input: "\x1b[<0;10;10M", want: true},
		"wheel":               {input: "\x1b[<64;10;10M", want: true},
		"paste":               {input: "\x1b[200~text\x1b[201~", want: true},
		"focus":               {input: "\x1b[I", want: true},
		"loss of focus":       {input: "\x1b[O"},
		"notification answer": {input: "\x1b]99;i=bubbletea:p=?;a=focus:p=title,body\x1b\\"},
		"version answer":      {input: "\x1bP>|WezTerm 20240203\x1b\\"},
		"device attributes":   {input: "\x1b[?62;4c"},
		"capability":          {input: "\x1bP1+r524742\x1b\\"},
		"picture answer":      {input: "\x1b_Gi=7577;OK\x1b\\"},
		"cell size":           {input: "\x1b[6;20;10t"},
		"status":              {input: "\x1b[0n"},
	}
	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			in := uv.NewTerminalReader(strings.NewReader(tc.input), "xterm")
			events := make(chan uv.Event)

			go func() {
				defer close(events)

				//nolint:errcheck // The end of the input is the only error.
				_ = in.StreamEvents(t.Context(), events)
			}()

			n := 0
			for ev := range events {
				n++

				assert.Equal(t, tc.want, isActivity(ev), "%T", ev)
			}

			assert.Positive(t, n)
		})
	}
}

func TestCountdown(t *testing.T) {
	t.Parallel()

	for d, want := range map[time.Duration]string{
		time.Minute:              "1 minute",
		59900 * time.Millisecond: "1 minute",
		45 * time.Second:         "45 seconds",
		time.Second:              "1 second",
		time.Millisecond:         "1 second",
	} {
		assert.Equal(t, want, countdown(d), "%s", d)
	}
}
