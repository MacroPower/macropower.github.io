package ui

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	secretsView = "secrets"
	secretKind  = "Secret"
)

// secret is a Secret of the simulated cluster.
type secret struct {
	created time.Time
	name    string
	typ     string
	about   string
	labels  [][2]string // each has a key and a value
	data    []secretValue
}

// secretValue is an entry of a [secret].
type secretValue struct {
	key  string
	raw  string // the value without the base64 of Kubernetes
	text string // what a visitor reads after decoding, when it is not raw
}

// encoded is the value in the base64 of Kubernetes.
func (v secretValue) encoded() string { return base64.StdEncoding.EncodeToString([]byte(v.raw)) }

// releaseSecret is the name of the Secret that holds a revision of the
// coffee-operator.
func releaseSecret(revision int) string {
	return fmt.Sprintf("sh.helm.release.v1.%s.v%d", coffeeOperator, revision)
}

// secrets are the Secrets of the cluster as they are now. Their values are jokes.
// The bootstrap token leads to the hidden clip, because its token-secret is the
// base64 of the command that plays it.
func (c *cluster) secrets() []secret {
	const opaque = "Opaque"

	return []secret{
		{
			name: "admin-credentials", typ: opaque, created: c.born, about: "The login of the admin.",
			data: []secretValue{{key: "username", raw: "admin"}, {key: "password", raw: "hunter2"}},
		},
		{
			name: "bootstrap-token-nggyup", typ: "bootstrap.kubernetes.io/token", created: c.born,
			about: "Lets a new node join the cluster.",
			data: []secretValue{
				{key: "token-id", raw: "nggyup"},
				{key: "token-secret", raw: base64.StdEncoding.EncodeToString([]byte(":" + encoreName))},
				{key: "usage-bootstrap-authentication", raw: "true"},
				{key: "usage-bootstrap-signing", raw: "true"},
			},
		},
		{
			name: "etcd-encryption-key", typ: opaque, created: c.born, about: "Protects what etcd stores.",
			data: []secretValue{{key: "key", raw: "base64 is not encryption"}},
		},
		{
			name: "promises", typ: opaque, created: c.born, about: "What the cluster does to its users.",
			data: []secretValue{
				{key: "giveYouUp", raw: "never"},
				{key: "letYouDown", raw: "never"},
				{key: "runAroundAndDesertYou", raw: "never"},
			},
		},
		{
			name: releaseSecret(c.revision), typ: "helm.sh/release.v1", created: c.released,
			about: "The chart and the values of the " + coffeeOperator.String() + ", as Helm stores them.",
			labels: [][2]string{
				{"name", coffeeOperator.String()},
				{"owner", helmCommand},
				{"status", releaseStatus},
				{"version", strconv.Itoa(c.revision)},
			},
			data: []secretValue{c.release()},
		},
	}
}

// secretsTable lists the Secrets as they are now.
func secretsTable(c *cluster) *table {
	t := &table{
		kind: secretsView, scope: namespace, verb: describeVerb, noun: [2]string{"secret", "secrets"},
		cols: []column{
			{title: "NAME", least: 28},
			{title: "TYPE", least: 12, drop: 1},
			{title: "DATA", right: true, drop: 2},
			{title: "AGE", right: true, wide: 6, age: true},
		},
	}
	now := c.clock()

	for _, s := range c.secrets() {
		t.add(
			secretResource(&s, now), word(s.name), word(s.typ), number(len(s.data)),
			cell{text: uptime(now.Sub(s.created)), num: -float64(s.created.UnixNano())},
		)
	}

	return t
}

// secretResource describes s with its values in base64. The other of the
// returned resource holds the decoded values, and its other is the first one again.
func secretResource(s *secret, now time.Time) *resource {
	count := fmt.Sprintf("%d values", len(s.data))
	if len(s.data) == 1 {
		count = "1 value"
	}

	fields := []field{
		{label: "Namespace", path: "metadata.namespace", str: namespace},
		{path: "metadata.creationTimestamp", str: s.created.UTC().Format(time.RFC3339)},
	}

	labels := make([]string, len(s.labels))
	for i, l := range s.labels {
		labels[i] = l[0] + "=" + l[1]
		fields = append(fields, field{path: "metadata.labels." + l[0], str: l[1]})
	}

	fields = append(fields,
		field{label: "Labels", list: labels, kind: listField},
		field{label: "Type", path: "type", str: s.typ},
	)

	encoded := &resource{
		kind: secretKind, api: "v1", name: s.name, title: s.name, about: s.about, fields: fields,
		sub: []string{s.typ, count, uptime(now.Sub(s.created)) + " old"},
	}
	decoded := *encoded
	encoded.other, decoded.other = &decoded, encoded
	decoded.decoded = true

	// Without spare capacity, each append copies the fields that both have.
	encoded.fields, decoded.fields = slices.Clip(fields), slices.Clip(fields)

	for _, v := range s.data {
		path := "data." + v.key
		encoded.fields = append(encoded.fields,
			field{label: v.key, str: fmt.Sprintf("%d bytes", len(v.raw))},
			field{path: path, str: v.encoded(), kind: textField},
		)
		decoded.fields = append(decoded.fields,
			field{label: v.key, path: path, str: cmp.Or(v.text, v.raw), kind: textField},
		)
	}

	return encoded
}

// decode shows the values of a Secret in place of their base64, and the base64
// again on a repeat. A table opens the YAML for it.
func (m *model) decode() {
	res := m.top().resource()
	if res == nil || res.other == nil {
		return
	}

	r, ok := m.top().(*reader)
	if !ok {
		m.push(yamlReader(res.other))

		return
	}

	next := yamlReader(res.other)
	if r.kind == describeKind {
		next = describeReader(res.other)
	}

	r.res, r.build = next.res, next.build
	r.width = 0 // The next layout renders the text again.
}

// decodeHint is the key of [model.decode] on a screen about r.
func decodeHint(r *resource) hint {
	h := hint{show: "x", what: "Decode", rank: 2}
	if r.decoded {
		h.what = "Encode"
	}

	return h
}

// releaseStatus is the status of the one release that the cluster keeps.
const releaseStatus = "deployed"

type (
	// Release is the part of a Helm release that the cluster knows. Its fields
	// have the names that Helm gives them.
	release struct {
		Name      string         `json:"name"`
		Info      releaseInfo    `json:"info"`
		Chart     releaseChart   `json:"chart"`
		Config    map[string]any `json:"config"`
		Namespace string         `json:"namespace"`
		Version   int            `json:"version"`
	}

	releaseInfo struct {
		Description string `json:"description"`
		Status      string `json:"status"`
		Notes       string `json:"notes"`
	}

	releaseChart struct {
		Metadata chartMetadata `json:"metadata"`
	}

	chartMetadata struct {
		Name       string `json:"name"`
		Version    string `json:"version"`
		APIVersion string `json:"apiVersion"`
		AppVersion string `json:"appVersion"`
	}
)

// firstRelease is the release that breaks the coffee-operator. Sessions share it.
var firstRelease = sync.OnceValue(func() secretValue { return releaseValue(noBeans, 1) })

// releaseValue is the value of the Secret of a Helm release. As in Helm, it is
// JSON in gzip in base64, before Kubernetes adds base64 of its own.
func releaseValue(beans string, revision int) secretValue {
	_, version, _ := strings.Cut(podImage[coffeeOperator], ":")
	r := release{
		Name: coffeeOperator.String(),
		Info: releaseInfo{
			Description: "Install complete", Status: releaseStatus, Notes: "No beans, no coffee.",
		},
		Chart: releaseChart{Metadata: chartMetadata{
			Name:       coffeeOperator.String(),
			Version:    strings.TrimPrefix(version, "v"),
			APIVersion: "v2",
			AppVersion: version,
		}},
		Config: map[string]any{"beans": beans}, Version: revision, Namespace: namespace,
	}

	if revision > 1 {
		r.Info.Description = "Upgrade complete"
	}

	// As in Helm, 0 and an integer without a leading zero are numbers, and every
	// other value is a string.
	n, err := strconv.ParseInt(beans, 10, 64)
	if err == nil && (beans == noBeans || beans[0] != '0') {
		r.Config["beans"] = n
	}

	var text, zipped bytes.Buffer

	src, _ := json.Marshal(r)         //nolint:errcheck,errchkjson // It holds only numbers and strings.
	json.Indent(&text, src, "", "  ") //nolint:errcheck,gosec // Marshal returns valid JSON.

	w := gzip.NewWriter(&zipped)
	w.Write(src) //nolint:errcheck,gosec // A buffer takes everything.
	w.Close()    //nolint:errcheck,gosec // A buffer takes everything.

	return secretValue{
		key: "release", raw: base64.StdEncoding.EncodeToString(zipped.Bytes()), text: text.String(),
	}
}
