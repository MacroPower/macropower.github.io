package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShellWildcards(t *testing.T) {
	t.Parallel()

	const promises = "secrets/promises/giveYouUp secrets/promises/letYouDown secrets/promises/runAroundAndDesertYou"

	for line, want := range map[string]string{
		"echo *":                              "posts secrets",
		"echo * a *":                          "posts secrets a posts secrets",
		"echo p* *s *o*t* *cr*":               "posts posts secrets posts secrets",
		"echo secrets/promises/*":             promises,
		"echo secrets/prom*/*You*":            promises,
		"echo ./secrets//promises/l*":         "./secrets//promises/letYouDown",
		"echo /etc/*s*":                       "/etc/hostname /etc/os-release /etc/passwd /etc/resolv.conf",
		"echo /*":                             "/etc /root /var",
		"echo */":                             "posts/ secrets/",
		"echo /etc/*/":                        "/etc/*/",
		"echo /etc/passwd/*":                  "/etc/passwd/*",
		"echo ../*/secrets/pr*":               "../etcd/secrets/promises",
		"echo */../p*":                        "posts/../posts secrets/../posts",
		"echo ~/*":                            "/root/todo.txt",
		"echo ~/.*":                           "/root/.ash_history",
		"echo ~/*history":                     "/root/*history",
		"echo $HOME/t*":                       "/root/todo.txt",
		"echo x* p*x posts/nope*":             "x* p*x posts/nope*",
		`echo '*' "*" \* "p"* 'p*' pos\ts*`:   "* * * posts p* posts",
		`echo 'p\osts'* p\\osts*`:             `p\osts* p\osts*`,
		"echo ? p?sts [p]osts [p]*":           "? p?sts [p]osts [p]*",
		"cat secrets/promises/l* | base64 -d": "never",
		"cat secrets/promises/x*":             "cat: can't open 'secrets/promises/x*': No such file or directory",
		"cd p* | echo *":                      "posts secrets",
		"wh*":                                 "sh: wh*: not found",
		"rm *":                                "rm: can't remove 'posts': Read-only file system\nrm: can't remove 'secrets': Read-only file system",
		"echo a > *":                          "sh: can't create *: Read-only file system",
	} {
		t.Run(line, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, output(t, startShell(t, 80, 24), line))
		})
	}

	m := startShell(t, 80, 24)

	var posts []string

	for name := range strings.SplitSeq(output(t, m, "ls posts"), "\n") {
		posts = append(posts, "posts/"+name)
	}

	require.Greater(t, len(posts), 1)
	assert.Equal(t, strings.Join(posts, "\n"), output(t, m, "ls posts/*"))
	assert.True(t, strings.HasPrefix(output(t, m, "cat posts/*"), output(t, m, "cat "+posts[0])+"\n# "),
		"the second post follows the first one")
}

// The slash is after the hyphen in the order of the characters, so the order of
// the paths can differ from the order of the directories.
func TestShellSortsWildcards(t *testing.T) {
	t.Parallel()

	file := &node{name: "x", text: func() string { return "" }}
	s := &shell{cwd: &node{kids: []*node{
		{name: "a", kids: []*node{file}},
		{name: "a-b", kids: []*node{file}},
	}}}

	got, ok := s.glob(shellWord{text: "*/*", pattern: "*/*"}, shellWords)
	assert.True(t, ok)
	assert.Equal(t, []string{"a-b/x", "a/x"}, got)
}

// Each "*/.." multiplies the paths, so a short line can match very many of them.
func TestShellLimitsWildcards(t *testing.T) {
	t.Parallel()

	const tooLong = "sh: Argument list too long"

	m := startShell(t, 80, 24)

	for line, want := range map[string]string{
		"echo " + strings.Repeat("*/../", 38) + "*":      tooLong,
		"echo " + strings.Repeat("*/../", 38) + "nope":   tooLong,
		"echo " + strings.Repeat("*/* ", 40):             tooLong,
		"echo */* | echo " + strings.Repeat("/*/* ", 33): tooLong,
		"echo " + strings.Repeat("* ", 97):               strings.TrimSpace(strings.Repeat("posts secrets ", 97)),
		"echo " + strings.Repeat("a ", 97):               strings.TrimSpace(strings.Repeat("a ", 97)),
	} {
		assert.Equal(t, want, output(t, m, line), line)
	}

	s := topAs[*shell](t, m)

	// The wildcard matches two directories, and a word without a match is one word.
	for word, least := range map[string]int{"*": 2, "a": 1} {
		for room := range 4 {
			_, ok := s.glob(shellWord{text: word, pattern: word}, room)
			assert.Equal(t, room >= least, ok, "%s in a room of %d", word, room)
		}
	}

	// A listing also stops soon after the limit.
	assert.Less(t, len(runLs(s, slices.Repeat([]string{"/etc"}, 10_000), "")), shellOutBytes+200)
}
