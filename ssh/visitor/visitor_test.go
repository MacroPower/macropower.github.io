package visitor_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

func TestNew(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", 1000)
	tcs := map[string]struct {
		user, version, term, keyExchange string
		want                             visitor.Facts
	}{
		"openssh": {
			user: "jacob", version: "SSH-2.0-OpenSSH_10.6", term: "tmux-256color", keyExchange: "mlkem768x25519-sha256",
			want: visitor.Facts{
				User: "jacob", Client: "OpenSSH_10.6", Terminal: "tmux-256color", KeyExchange: "mlkem768x25519-sha256",
			},
		},
		"version with a comment": {
			version: "SSH-2.0-OpenSSH_9.6p1 Ubuntu-3ubuntu13.5",
			want:    visitor.Facts{Client: "OpenSSH_9.6p1"},
		},
		"version with a hyphen":     {version: "SSH-2.0-my-client", want: visitor.Facts{Client: "my-client"}},
		"version without a program": {version: "SSH-2.0"},
		"nothing":                   {},
		"escape codes": {
			user:    "\x1b]0;title\a\x1b[31mjacob\x1b[2J\r\n",
			version: "SSH-2.0-\x1b[2Jclient",
			term:    "\x1b[Hxterm",
			want: visitor.Facts{
				User: "]0;title[31mjacob[2J", Client: "[2Jclient", Terminal: "[Hxterm", UserChanged: true,
			},
		},
		"8-bit escape code": {
			user: "a\x9b2Jb\u009b2Jc",
			want: visitor.Facts{User: "a\ufffd2Jb2Jc", UserChanged: true},
		},
		"right-to-left":      {user: "a\u202eb", want: visitor.Facts{User: "ab", UserChanged: true}},
		"only control codes": {user: "\x1b\x00 \t", want: visitor.Facts{UserChanged: true}},
		"long values": {
			user: long, version: "SSH-2.0-" + long, term: long,
			want: visitor.Facts{User: long[:64], Client: long[:64], Terminal: long[:64], UserChanged: true},
		},
	}

	for name, tc := range tcs {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, visitor.New(tc.user, tc.version, tc.term, tc.keyExchange))
		})
	}
}
