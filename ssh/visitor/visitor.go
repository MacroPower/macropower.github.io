// Package visitor describes the visitor of a session. The server fills in the
// [Facts], and only that visitor sees them.
package visitor

import (
	"strings"
	"time"
	"unicode"
)

// maxFact is the most characters that a fact holds.
const maxFact = 64

// Facts are what the server knows about a visitor when a session starts. The
// client chooses most of them. A fact that the server does not know is empty.
//
// Create instances with [New].
type Facts struct {
	User        string // the name that the visitor logs in with
	Client      string // the SSH client, such as OpenSSH_10.6
	Terminal    string // the TERM variable, such as xterm-256color
	KeyExchange string // the algorithm, such as mlkem768x25519-sha256
	UserChanged bool   // whether User differs from the name that the client sent
}

// New creates new [Facts] that are safe to print. The version is the whole line
// that the client identifies itself with, such as "SSH-2.0-OpenSSH_10.6". New
// cuts long values.
func New(user, version, term, keyExchange string) Facts {
	name := clean(user)

	return Facts{
		User:        name,
		UserChanged: name != user,
		Client:      clean(software(version)),
		Terminal:    clean(term),
		KeyExchange: clean(keyExchange),
	}
}

// RoundTrip is the time that a message takes to the client and back. The app
// gets it as an event after its start, and never from a client that does not
// answer.
type RoundTrip time.Duration

// software returns the name of the client in a version line, which has the form
// "SSH-protocol-software comment".
func software(version string) string {
	parts := strings.SplitN(version, "-", 3)
	if len(parts) < 3 {
		return ""
	}

	name, _, _ := strings.Cut(parts[2], " ")

	return name
}

func clean(s string) string {
	r := []rune(strings.TrimSpace(strings.Map(Printable, s)))

	return string(r[:min(len(r), maxFact)])
}

// joiner holds the parts of some emoji together.
const joiner = '\u200d'

// Printable is a mapping for [strings.Map]. It drops the characters that can
// change the terminal or the order of the text.
func Printable(r rune) rune {
	if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) && r != joiner {
		return -1
	}

	return r
}
