package server

import (
	"fmt"
	"math"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

// maxNotice is the most time between the notice of the idle timeout and the end
// of the session.
const maxNotice = time.Minute

// idleTimer gives notice before a time without input ends a session.
//
// Create instances with [newIdleTimer].
type idleTimer struct {
	warning *time.Timer
	timeout *time.Timer
	idle    time.Duration
	notice  time.Duration // from the warning to the timeout

	mu      sync.Mutex
	stopped bool // guarded by mu
}

// newIdleTimer starts a new [idleTimer] that calls end after idle. Before that,
// it calls warn with the time that is left. That is [maxNotice], or half of
// idle when idle is short.
func newIdleTimer(idle time.Duration, warn func(left time.Duration), end func()) *idleTimer {
	notice := min(maxNotice, idle/2)

	return &idleTimer{
		warning: time.AfterFunc(idle-notice, func() { warn(notice) }),
		timeout: time.AfterFunc(idle, end),
		idle:    idle,
		notice:  notice,
	}
}

// reset starts the time again, and so the timer warns again. It does nothing
// after [idleTimer.stop], because input can arrive after the session ends, and
// a running timer keeps the program in memory through its warning.
func (t *idleTimer) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.stopped {
		return
	}

	t.warning.Reset(t.idle - t.notice)
	t.timeout.Reset(t.idle)
}

// stop ends the timer for good.
func (t *idleTimer) stop() {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.stopped = true
	t.warning.Stop()
	t.timeout.Stop()
}

// isActivity reports whether an event in the input shows that the visitor is
// there. The return to the window counts, because the notice brings the visitor
// back. The switch to another window does not count, and neither do the answers
// of the terminal. Bubble Tea can ask the terminal a question to send the
// notice, and that answer must not keep the session open.
func isActivity(ev uv.Event) bool {
	switch ev.(type) {
	case uv.KeyEvent, uv.MouseEvent, uv.PasteStartEvent, uv.PasteEvent, uv.PasteEndEvent, uv.FocusEvent:
		return true
	default:
		return false
	}
}

// evictionNotice shows a desktop notification that the session ends after left.
// Bubble Tea sends it only to a terminal that supports notifications.
func evictionNotice(left time.Duration) tea.Cmd {
	return tea.SendNotification(tea.Notification{
		Title:             "Pod eviction in " + countdown(left),
		Body:              "Press a key to keep your session on jacobcolvin.com.",
		OnlyWhenUnfocused: true,
	})
}

// countdown writes a time of at most a minute in words.
func countdown(d time.Duration) string {
	switch s := int(math.Ceil(d.Seconds())); s {
	case 60:
		return "1 minute"
	case 1:
		return "1 second"
	default:
		return fmt.Sprintf("%d seconds", s)
	}
}
