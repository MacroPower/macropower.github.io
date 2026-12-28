package ui

import (
	"encoding/json"
	"fmt"
	"time"

	"golang.org/x/time/rate"
)

// state is what a restart must not reset. Each time says when a limit is fully
// available again.
type state struct {
	Clip     time.Time `json:"clip"`
	Pictures time.Time `json:"pictures"`
}

// State returns the use of the limits on the clip and on the sharp pictures,
// which exist because of the traffic. Pass it to [App.Restore] in the next
// process, so that a restart does not allow more traffic.
func (a *App) State() string {
	now := time.Now()

	//nolint:errcheck,errchkjson // The times are at most hours from now, so they have a text.
	b, _ := json.Marshal(state{
		Clip:     fullAt(a.encores, now),
		Pictures: fullAt(a.gallery.turns, now),
	})

	return string(b)
}

// Restore continues with the limits of the [App] that returned text. Call it at
// most one time, before the first session starts. It changes nothing when it
// returns an error.
func (a *App) Restore(text string) error {
	var s state

	err := json.Unmarshal([]byte(text), &s)
	if err != nil {
		return fmt.Errorf("parse the state: %w", err)
	}

	now := time.Now()
	spendUntil(a.encores, s.Clip, now)
	spendUntil(a.gallery.turns, s.Pictures, now)

	return nil
}

// fullAt returns when l is full again. That time does not depend on now, so it
// can outlive the process.
func fullAt(l *rate.Limiter, now time.Time) time.Time {
	return now.Add(refill(l, float64(l.Burst())-l.TokensAt(now))).UTC()
}

// spendUntil takes tokens from l, which must be new, so that it is full again
// at full. When that is later than an empty limiter needs, l is empty at now.
func spendUntil(l *rate.Limiter, full, now time.Time) {
	empty := full.Add(-refill(l, float64(l.Burst())))
	if empty.After(now) {
		empty = now
	}

	l.AllowN(empty, l.Burst())
}

// refill returns how long l takes to get tokens.
func refill(l *rate.Limiter, tokens float64) time.Duration {
	return time.Duration(tokens / float64(l.Limit()) * float64(time.Second))
}
