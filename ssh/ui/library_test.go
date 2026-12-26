package ui

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLibrary(t *testing.T) {
	t.Parallel()

	l := newLibrary()

	var renders atomic.Int32

	get := func(url string) string {
		return l.page(pageKey{url: url}, func(k pageKey) page {
			renders.Add(1)

			return newPage([]string{k.url}, nil)
		}).lines[0]
	}

	var wg sync.WaitGroup

	for range 10 {
		wg.Go(func() { assert.Equal(t, "first", get("first")) })
	}

	wg.Wait()
	assert.EqualValues(t, 1, renders.Load(), "sessions share a page")

	// The page that nobody used for the longest time makes room for a new one.
	for i := range libraryPages {
		get(strconv.Itoa(i))
		get("first")
	}

	assert.Len(t, l.pages, libraryPages)
	assert.EqualValues(t, 1+libraryPages, renders.Load())
	get(strconv.Itoa(libraryPages - 1))
	assert.EqualValues(t, 1+libraryPages, renders.Load(), "a recent page remains")
	get("0")
	assert.EqualValues(t, 2+libraryPages, renders.Load(), "the oldest page does not")
}
