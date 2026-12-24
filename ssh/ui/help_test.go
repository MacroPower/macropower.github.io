package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHelpColumnsHaveRoom(t *testing.T) {
	t.Parallel()

	const gap = 2

	check := func(keys, what string) {
		assert.LessOrEqual(t, width(keys), helpKeys-gap, keys)
		assert.LessOrEqual(t, width(what), helpColumn-helpKeys-gap, what)
	}

	for _, g := range helpGroups {
		for _, k := range g.keys {
			check(k.keys, k.what)
		}
	}

	for _, c := range commands {
		check(":"+c.names[0], c.what)
	}

	for w := range 121 {
		for _, l := range helpLines(min(w, measure), max(1, w))[4:] {
			if w >= helpColumn-gap {
				assert.LessOrEqual(t, width(l), w)
			}
		}
	}
}
