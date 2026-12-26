package ui

import (
	"path"
	"slices"
	"strings"
)

// shellWord is a word of a line, before the shell expands the wildcards in it.
type shellWord struct {
	text    string
	pattern string // text for [path.Match], where only a wildcard has no backslash
}

// literalPattern escapes the characters that [path.Match] does not match with
// themselves.
var literalPattern = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`)

// expand replaces each word with the paths that it matches. It reports false
// when the line then has more than [shellWords] words.
func (s *shell) expand(stages [][]shellWord) ([][]string, bool) {
	out := make([][]string, len(stages))
	room := shellWords

	for i, words := range stages {
		for _, w := range words {
			found, ok := s.glob(w, room)
			if !ok {
				return nil, false
			}

			out[i] = append(out[i], found...)
			room -= len(found)
		}
	}

	return out, true
}

// glob returns the paths that a word matches in sorted order, or the text of the
// word when nothing matches. It reports false when it finds more than most
// paths. The same limit applies after each part of the path, because each "*/.."
// of a word such as "*/../*/../*" multiplies the paths.
func (s *shell) glob(w shellWord, most int) ([]string, bool) {
	type match struct {
		node *node
		path string
	}

	found := []match{{node: s.cwd}}
	if strings.HasPrefix(w.text, "/") {
		found[0].node, _ = s.cwd.walk("/")
	}

	patterns := strings.Split(w.pattern, "/")

	for i, part := range strings.Split(w.text, "/") {
		var next []match

		for _, m := range found {
			if i > 0 {
				m.path += "/"
			}

			if part == "" || part == "." || part == ".." {
				if n, problem := m.node.walk("./" + part); problem == "" {
					next = append(next, match{node: n, path: m.path + part})
				}

				continue
			}

			for _, k := range m.node.kids {
				hidden := strings.HasPrefix(k.name, ".") && !strings.HasPrefix(part, ".")

				ok, err := path.Match(patterns[i], k.name)
				if ok && err == nil && !hidden {
					next = append(next, match{node: k, path: m.path + k.name})
				}
			}
		}

		if len(next) > most {
			return nil, false
		}

		found = next
	}

	if len(found) == 0 {
		return []string{w.text}, most > 0
	}

	paths := make([]string, len(found))
	for i, m := range found {
		paths[i] = m.path
	}

	slices.Sort(paths)

	return paths, true
}
