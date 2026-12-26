package ui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
)

func FuzzWidth(f *testing.F) {
	for _, s := range []string{
		"", "plain text", "\x1b[1;38;2;1;2;3mbold\x1b[m text", "│ a │", "日本", "e\u0301", "1\ufe0f\u20e3", "👩\u200d💻 x",
		"\x1b]8;;https://a.io\x07a\x1b]8;;\x07", "a\tb\nc\r\nd", "\x1b[2Jx", "\x1b[", "\x1b[1", "\x9b1mx", "a\xffb", "\xe2\x94", "\x7f",
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, s string) {
		assert.Equal(t, ansi.StringWidth(s), width(s), "%q", s)
	})
}
