package ui

import (
	"cmp"
	"slices"
	"strings"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

// The places of the simulated files that other code names.
const (
	etcdData  = "/var/lib/etcd"
	shellHome = "/root"
)

// The errors of a path.
const (
	noFile = "No such file or directory"
	notDir = "Not a directory"
	isDir  = "Is a directory"
)

// node is a file or a directory that exists only in the memory of a [shell].
type node struct {
	text   func() string // nil for a directory
	parent *node         // the root is its own parent, so ".." cannot leave the tree
	name   string
	kids   []*node // sorted by name
}

// shellFiles returns the root of the files in the pod of etcd.
func shellFiles(c *cluster, s *content.Site) *node {
	root := &node{}
	root.parent = root

	add := func(path string, text func() string) {
		at := root
		parts := strings.Split(strings.TrimPrefix(path, "/"), "/")

		for i, name := range parts {
			next := at.kid(name)
			if next == nil {
				next = &node{name: name, parent: at}
				at.kids = append(at.kids, next)
				slices.SortFunc(at.kids, func(a, b *node) int { return cmp.Compare(a.name, b.name) })
			}

			if i == len(parts)-1 {
				next.text = text
			}

			at = next
		}
	}
	lines := func(path string, ls ...string) {
		add(path, func() string { return strings.Join(ls, "\n") + "\n" })
	}
	value := func(name, key string) string { return etcdData + "/secrets/" + name + "/" + key }

	lines("/etc/hostname", c.pods[etcd].name)
	lines("/etc/os-release", `NAME="Kitchen Linux"`, `VERSION="3 cups"`, `ID=kitchen`)
	lines("/etc/passwd",
		"root:x:0:0:root:"+shellHome+":/bin/sh",
		"coffee:x:418:418:Not a teapot:/var/empty:/sbin/nologin",
		"jacob:x:1000:1000:Needs coffee:/home/jacob:/sbin/nologin",
	)
	lines(
		"/etc/resolv.conf",
		"# It is always this file.",
		"nameserver 10.96.0.10",
		"search "+namespace+".svc.cluster.local",
	)
	// The history is from the time of the first release, which an upgrade
	// replaces. It shows how to decode the one that breaks the coffee-operator.
	lines(shellHome+"/.ash_history",
		"df -h",
		"iostat",
		"order new-disk --fastest",
		"cat "+value(releaseSecret(1), firstRelease().key)+" | base64 -d | base64 -d | gunzip",
		"echo 0 beans. There is the problem.",
	)
	lines(shellHome+"/todo.txt",
		"[x] Store the whole site",
		"[ ] Buy a faster disk",
		"[x] Keep only the last revision of each Helm release",
		"[ ] Encrypt the secrets. The key is already next to them.",
		"[ ] Find out who set the beans of the "+coffeeOperator.String(),
	)

	for _, sec := range c.secrets() {
		for _, v := range sec.data {
			lines(value(sec.name, v.key), v.encoded())
		}
	}

	for i := range s.Posts {
		p := &s.Posts[i]
		add(etcdData+"/posts/"+p.Slug+".md", func() string {
			return "# " + p.Title + "\n\n" + strings.TrimSpace(p.Body) + "\n"
		})
	}

	return root
}

func (n *node) dir() bool { return n.text == nil }

func (n *node) kid(name string) *node {
	i := slices.IndexFunc(n.kids, func(k *node) bool { return k.name == name })
	if i < 0 {
		return nil
	}

	return n.kids[i]
}

// path is the absolute path of n.
func (n *node) path() string {
	if n.parent == n {
		return "/"
	}

	return strings.TrimSuffix(n.parent.path(), "/") + "/" + n.name
}

// show is the name of n, with a slash after the name of a directory.
func (n *node) show() string {
	if n.dir() {
		return n.name + "/"
	}

	return n.name
}

// walk returns the node at a path, which starts at n when it is relative. It
// returns the reason instead when nothing has the path. The path selects only
// among the nodes of the tree of n.
func (n *node) walk(path string) (*node, string) {
	if path == "" {
		return nil, noFile
	}

	if strings.HasPrefix(path, "/") {
		for n.parent != n {
			n = n.parent
		}
	}

	for part := range strings.SplitSeq(path, "/") {
		if !n.dir() {
			return nil, notDir
		}

		switch part {
		case "", ".":
		case "..":
			n = n.parent
		default:
			n = n.kid(part)
		}

		if n == nil {
			return nil, noFile
		}
	}

	return n, ""
}
