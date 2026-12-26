package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

func TestHeaderFacts(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	openssh := visitor.New("jacob", "SSH-2.0-OpenSSH_10.6", "xterm-256color", "mlkem768x25519-sha256")
	owner := []string{"Context: jacobcolvin.com", "Owner: Jacob Colvin"}
	tcs := map[string]struct {
		visitor visitor.Facts
		trip    time.Duration
		want    []string // the rows after those of the owner
	}{
		"every fact": {
			visitor: openssh, trip: 23400 * time.Microsecond,
			want: []string{"User: jacob", "Client: OpenSSH_10.6, xterm", "Kex: mlkem768x25519-sha256", "RTT: 23ms"},
		},
		"no answer": {
			visitor: openssh,
			want:    []string{"User: jacob", "Client: OpenSSH_10.6, xterm", "Kex: mlkem768x25519-sha256"},
		},
		"no facts": {},
		"fast":     {trip: 80 * time.Microsecond, want: []string{"RTT: <1ms"}},
		"only a client": {
			visitor: visitor.Facts{Client: "OpenSSH_10.6"},
			want:    []string{"Client: OpenSSH_10.6"},
		},
		"only a terminal": {
			visitor: visitor.Facts{Terminal: "xterm-ghostty"},
			want:    []string{"Client: ghostty"},
		},
		"name without a width": {visitor: visitor.Facts{User: "\u200d"}},
		"name with escape codes": {
			visitor: visitor.New("\x1b[31mjacob\x1b[2J\r\n", "", "", ""),
			want:    []string{"User: [31mjacob[2J"},
		},
		"long values": {
			visitor: visitor.New(strings.Repeat("x", 100), "SSH-2.0-OpenSSH_for_Windows_9.5", "xterm-256color",
				"sntrup761x25519-sha512@openssh.com"),
			want: []string{
				"User: " + strings.Repeat("x", 25) + ellipsis,
				"Client: OpenSSH_for_Windows_9.5, " + ellipsis,
				"Kex: sntrup761x25519-sha512",
			},
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := newModel(site, newLibrary(), today)
			m.meet(tc.visitor)
			resize(m, 120, 36)

			if tc.trip > 0 {
				m.Update(visitor.RoundTrip(tc.trip))
			}

			fits(t, m, name)

			var got []string

			for _, l := range strings.Split(m.View().Content, "\n")[:headerRows] {
				p := []rune(plainText(l))
				if f := strings.Join(strings.Fields(string(p[:viewsAt])), " "); f != "" {
					got = append(got, f)
				}
			}

			assert.Equal(t, slices.Concat(owner, tc.want), got)
			assert.NotContains(t, m.View().Content, "\x1b[2J")
		})
	}
}

// The answer of the client can arrive while a clip hides the header.
func TestRoundTripDuringClip(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":rr", "enter")
	require.NotNil(t, m.encore)
	m.Update(visitor.RoundTrip(5 * time.Millisecond))
	press(m, "x")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "5ms")
}
