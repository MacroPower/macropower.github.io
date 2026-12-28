package server

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"
)

// comeBack is the command that opens the public site.
const comeBack = "ssh tui.jacobcolvin.com"

// PostCounter is an optional interface of the app of a session. The server
// calls PostsRead after the app ends, and tells the visitor the result.
type PostCounter interface {
	// PostsRead returns how many posts the visitor read.
	PostsRead() int
}

func postsRead(app tea.Model) int {
	if c, ok := app.(PostCounter); ok {
		return c.PostsRead()
	}

	return 0
}

// Refuser is an optional interface of the app of a session. The server calls
// Refusal after the app ends.
type Refuser interface {
	// Refusal returns one line that says why the app did not serve the
	// visitor, or "" when it did. The line replaces the farewell, and the
	// session ends with a nonzero exit status.
	Refusal() string
}

func refusal(app tea.Model) string {
	if r, ok := app.(Refuser); ok {
		return r.Refusal()
	}

	return ""
}

// farewell is what a visitor reads after a visit that took d. The user must be
// safe to print, as in [visitor.Facts].
func farewell(user string, d time.Duration, posts int) string {
	var b strings.Builder

	b.WriteString("Thanks for visiting")

	// A name can hold only characters without a width.
	if ansi.StringWidth(user) > 0 {
		b.WriteString(", " + user)
	}

	b.WriteString(". " + visitLength(d))

	switch {
	case posts == 1:
		b.WriteString(", 1 post read")
	case posts > 1:
		fmt.Fprintf(&b, ", %d posts read", posts)
	}

	b.WriteString(". Come back any time: " + comeBack)

	return b.String()
}

// visitLength formats d in minutes, and a visit of less than a minute in
// seconds.
func visitLength(d time.Duration) string {
	hours, minutes := int(d.Hours()), int(d.Minutes())%60

	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", max(1, int(d.Seconds())))
	case hours == 0:
		return fmt.Sprintf("%dm", minutes)
	case minutes == 0:
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
}
