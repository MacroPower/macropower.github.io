package ui

import (
	"slices"
	"sync"
)

// libraryPages is how many pages a [library] keeps. The longest post takes
// about 0.4 MB, and each article has a page for every width that visitors use.
const libraryPages = 32

// library holds the articles that visitors opened last. Sessions share it,
// because rendering a long post takes more CPU time than anything else that a
// session does. It is safe for concurrent use.
type library struct {
	pages map[pageKey]func() page // guarded by mu
	used  []pageKey               // the last used key is at the end, guarded by mu
	mu    sync.Mutex
}

// pageKey says what a page shows. The web address of an article decides its
// title and its facts.
type pageKey struct {
	url, body   string
	width, room int
	pictures    bool
}

func newLibrary() *library { return &library{pages: map[pageKey]func() page{}} }

// page returns the page of k, and renders it when no session did so before.
// Callers share the page, so they must not change it.
func (l *library) page(k pageKey, render func(pageKey) page) page {
	return l.entry(k, render)()
}

func (l *library) entry(k pageKey, render func(pageKey) page) func() page {
	l.mu.Lock()
	defer l.mu.Unlock()

	p, ok := l.pages[k]
	if ok {
		l.used = slices.DeleteFunc(l.used, func(x pageKey) bool { return x == k })
	} else {
		if len(l.used) == libraryPages {
			delete(l.pages, l.used[0])

			l.used = slices.Delete(l.used, 0, 1)
		}

		// Sessions that open the same page at the same time wait for one
		// render, and the others do not wait.
		p = sync.OnceValue(func() page { return render(k) })
		l.pages[k] = p
	}

	l.used = append(l.used, k)

	return p
}
