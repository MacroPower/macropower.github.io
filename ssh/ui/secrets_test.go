package ui

import (
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

const releaseName = "sh.helm.release.v1.coffee-operator.v1"

// secretManifest is the YAML of a Secret.
type secretManifest struct {
	Data       map[string]string `yaml:"data"`
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Type       string            `yaml:"type"`
	Metadata   struct {
		Labels    map[string]string `yaml:"labels"`
		Name      string            `yaml:"name"`
		Namespace string            `yaml:"namespace"`
	} `yaml:"metadata"`
}

// decode64 is base64 -d.
func decode64(t *testing.T, s string) string {
	t.Helper()

	out, err := base64.StdEncoding.DecodeString(s)
	require.NoError(t, err, s)

	return string(out)
}

// selectSecret opens the Secrets and moves to the one with a name.
func selectSecret(t *testing.T, m *model, name string) {
	t.Helper()
	press(m, ":secrets", "enter")

	for range m.table(secretsView).rows {
		if m.top().resource().name == name {
			return
		}

		press(m, "down")
	}

	require.Fail(t, "no such Secret", name)
}

// copySecret copies the YAML of a Secret as a visitor does.
func copySecret(t *testing.T, m *model, name string) secretManifest {
	t.Helper()
	selectSecret(t, m, name)
	press(m, "y")

	src := copied(t, press(m, "c"))

	var got secretManifest

	require.NoError(t, yaml.Unmarshal([]byte(src), &got), src)
	assert.Equal(t, name, got.Metadata.Name)

	for key, v := range got.Data {
		assert.Regexp(t, `\n  `+key+`: "?`+strings.ReplaceAll(v, "+", `\+`)+`"?\n`, src, "a value is on one line")
	}

	return got
}

// gunzip reads a Helm release as base64 -d | base64 -d | gunzip does.
func gunzip(t *testing.T, value string) string {
	t.Helper()

	r, err := gzip.NewReader(strings.NewReader(decode64(t, decode64(t, value))))
	require.NoError(t, err)

	out, err := io.ReadAll(r)
	require.NoError(t, err)

	return string(out)
}

func TestSecretValues(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	want := map[string]map[string]string{
		"admin-credentials": {"username": "admin", "password": "hunter2"},
		"bootstrap-token-nggyup": {
			"token-id": "nggyup", "token-secret": "OnJy",
			"usage-bootstrap-authentication": "true", "usage-bootstrap-signing": "true",
		},
		"etcd-encryption-key": {"key": "base64 is not encryption"},
		"promises":            {"giveYouUp": "never", "letYouDown": "never", "runAroundAndDesertYou": "never"},
	}

	press(m, ":secrets", "enter")

	list := names(topAs[*table](t, m))
	assert.Len(t, list, len(want)+1)
	assert.Contains(t, list, releaseName)

	for name, data := range want {
		got := map[string]string{}
		for key, v := range copySecret(t, m, name).Data {
			got[key] = decode64(t, v)
		}

		assert.Equal(t, data, got, name)
	}
}

func TestSecretsTable(t *testing.T) {
	t.Parallel()

	var got [][5]string

	for _, r := range secretsTable(start(t, 80, 24).kube).rows {
		got = append(got, [5]string{
			r.cells[0].text, r.cells[1].text, r.cells[2].text, r.cells[3].text, r.res.sub[1],
		})
	}

	assert.Equal(t, [][5]string{
		{"admin-credentials", "Opaque", "2", "412d", "2 values"},
		{"bootstrap-token-nggyup", "bootstrap.kubernetes.io/token", "4", "412d", "4 values"},
		{"etcd-encryption-key", "Opaque", "1", "412d", "1 value"},
		{"promises", "Opaque", "3", "412d", "3 values"},
		{releaseName, "helm.sh/release.v1", "1", "3d", "1 value"},
	}, got)
}

func TestSecretsSortByAge(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":secrets", "enter", "A")
	assert.Equal(t, releaseName, names(topAs[*table](t, m))[0], "the newest is first")
}

// No number key opens a Secret, so the header marks home, which is behind it.
func TestSecretsMarkHome(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":secrets", "enter")
	assert.Equal(t, "home", m.current())

	for _, k := range []string{"d", "y"} {
		press(m, k)
		assert.Empty(t, topAs[*reader](t, m).view(), k)
		assert.Equal(t, "home", m.current(), k)
		press(m, "esc")
	}
}

// The YAML has the layout of a Kubernetes Secret at every width. The decoded
// YAML differs only in the values.
func TestSecretManifests(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)

	for _, row := range secretsTable(m.kube).rows {
		for _, w := range []int{56, 76, unfolded} {
			var got [2]secretManifest

			for i, r := range []*resource{row.res, row.res.other} {
				src := plainText(strings.Join(r.yaml(w), "\n"))
				require.NoError(t, yaml.Unmarshal([]byte(src), &got[i]), src)
				assert.Equal(t, "v1", got[i].APIVersion)
				assert.Equal(t, "Secret", got[i].Kind)
				assert.Equal(t, namespace, got[i].Metadata.Namespace)
				assert.Equal(t, row.cells[1].text, got[i].Type)

				for _, l := range append(r.yaml(w), r.describe(w)...) {
					assert.LessOrEqual(t, width(l), w, plainText(l))
				}
			}

			for key, v := range got[0].Data {
				// Kubernetes ignores the line breaks.
				raw := decode64(t, v)
				if key == "release" {
					assert.JSONEq(t, gunzip(t, v), got[1].Data[key])
				} else {
					assert.Equal(t, raw, got[1].Data[key], key)
				}
			}

			assert.Len(t, got[1].Data, len(got[0].Data))

			got[0].Data, got[1].Data = nil, nil
			assert.Equal(t, got[0], got[1])
		}

		assert.Same(t, row.res, row.res.other.other)
	}
}

// The release holds the clue for the puzzle of the coffee-operator, and an
// upgrade replaces it.
func TestReleaseSecret(t *testing.T) {
	t.Parallel()

	type values struct {
		Info struct {
			Description string `json:"description"`
		} `json:"info"`
		Name    string         `json:"name"`
		Config  map[string]any `json:"config"`
		Version int            `json:"version"`
	}

	release := func(info string, beans any, version int) values {
		v := values{Name: "coffee-operator", Config: map[string]any{"beans": beans}, Version: version}
		v.Info.Description = info

		return v
	}

	read := func(m *model, name string) (secretManifest, values) {
		t.Helper()

		var v values

		s := copySecret(t, m, name)
		require.NoError(t, json.Unmarshal([]byte(gunzip(t, s.Data["release"])), &v))

		return s, v
	}

	m := start(t, 120, 36)
	s, v := read(m, releaseName)
	assert.Equal(t, "helm.sh/release.v1", s.Type)
	assert.Equal(t, map[string]string{
		"name": "coffee-operator", "owner": "helm", "status": "deployed", "version": "1",
	}, s.Metadata.Labels)
	assert.Equal(t, release("Install complete", 0.0, 1), v)
	assert.Contains(
		t, plainText(strings.Join(m.top().resource().describe(76), "\n")),
		"name=coffee-operator, owner=helm, status=deployed, version=1",
	)

	press(m, "x")
	assert.Contains(t, topAs[*reader](t, m).page.index.text, `"beans": 0`, "a visitor needs no other tools")

	// Every value that the upgrade takes makes a release.
	for beans, want := range map[string]any{
		"3": 3.0, "+1": 1.0, "010": "010", "0.5": "0.5", ".5": ".5", "1e999": "1e999",
		strings.Repeat("9", 30): strings.Repeat("9", 30),
	} {
		m := start(t, 120, 36)
		press(m, ":helm upgrade coffee-operator --set beans="+beans, "enter")
		press(m, ":secrets", "enter")

		list := topAs[*table](t, m)
		assert.NotContains(t, names(list), releaseName)
		assert.Regexp(t, `^\d+s$`, list.rows[len(list.rows)-1].cells[3].text, "the upgrade makes a new Secret")

		s, v := read(m, "sh.helm.release.v1.coffee-operator.v2")
		assert.Equal(t, "2", s.Metadata.Labels["version"])
		assert.Equal(t, release("Upgrade complete", want, 2), v)
	}
}

// The JSON of a release keeps its lines and its indent in the description and in
// the copied YAML.
func TestDecodedReleaseKeepsItsLines(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	selectSecret(t, m, releaseName)
	press(m, "d", "x")
	assert.Contains(
		t, plainText(strings.Join(m.top().resource().describe(76), "\n")),
		"\nrelease:\n  {\n    \"name\": \"coffee-operator\",\n    \"info\": {\n",
	)

	press(m, "y")
	assert.Contains(
		t, copied(t, press(m, "c")),
		"\n  release: |-\n    {\n      \"name\": \"coffee-operator\",\n      \"info\": {\n",
	)
}

func TestDecodeInPlace(t *testing.T) {
	t.Parallel()

	const encoded, decoded = "aHVudGVyMg==", "hunter2"

	for name, tc := range map[string]struct {
		keys          []string
		crumb         string
		before, after string
	}{
		"table":    {keys: []string{"x"}, crumb: "yaml", before: decoded, after: encoded},
		"yaml":     {keys: []string{"y"}, crumb: "yaml", before: encoded, after: decoded},
		"describe": {keys: []string{"d"}, crumb: "describe", before: "7 bytes", after: decoded},
		"enter":    {keys: []string{"enter"}, crumb: "describe", before: "7 bytes", after: decoded},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 80, 24)
			selectSecret(t, m, "admin-credentials")
			press(m, tc.keys...)

			shows := func(want, other string) string {
				t.Helper()
				fits(t, m, name)

				text := strings.Join(screenLines(m), "\n")
				assert.Contains(t, text, want)
				assert.NotContains(t, text, other)
				assert.Equal(t, []string{"home", "secrets", tc.crumb}, crumbs(m))

				return text
			}

			first := shows(tc.before, tc.after)

			press(m, "x")
			shows(tc.after, tc.before)
			press(m, "x")

			assert.Equal(t, first, shows(tc.before, tc.after))
		})
	}
}

// Decoding does not end a search, and the copy holds what the screen shows.
func TestDecodeKeepsTheReader(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	selectSecret(t, m, "promises")
	press(m, "y", "/", "never", "enter")

	r := topAs[*reader](t, m)
	assert.Empty(t, r.found)
	press(m, "x")
	assert.Same(t, r, m.top())
	assert.Len(t, r.found, 3)
	assert.Contains(t, copied(t, press(m, "c")), "giveYouUp: never\n")

	press(m, "d")
	assert.Contains(t, topAs[*reader](t, m).page.index.text, "never", "the description also shows the values")

	press(m, "esc", "y")
	assert.NotContains(t, topAs[*reader](t, m).page.index.text, "never", "the table does not keep them")
}

func TestDecodeHints(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	shows := func(want string) {
		t.Helper()

		text := strings.Join(screenLines(m), "\n")
		for _, h := range []string{"<x> Decode", "<x> Encode"} {
			assert.Equal(t, h == want, strings.Contains(text, h), h)
		}
	}

	press(m, ":secrets", "enter")
	shows("<x> Decode")

	press(m, "y")
	assert.Contains(t, screenLines(m)[22], "<c> Copy YAML", "a small window shows it")
	press(m, "esc")

	for _, k := range []string{"y", "d"} {
		press(m, k)
		shows("<x> Decode")
		press(m, "x")
		shows("<x> Encode")
		press(m, "esc")
	}

	// Nothing else has values to decode.
	for _, keys := range [][]string{{":pods", "enter"}, {"y"}, {"1"}, {"y"}, {"0"}, {"?"}} {
		press(m, keys...)
		shows("")

		before := m.top()
		press(m, "x")
		assert.Same(t, before, m.top())
	}
}

// The bootstrap token leads to the hidden clip.
func TestBootstrapTokenPlaysTheClip(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	command := decode64(t, decode64(t, copySecret(t, m, "bootstrap-token-nggyup").Data["token-secret"]))
	require.True(t, strings.HasPrefix(command, ":"), command)
	require.Nil(t, m.encore)

	press(m, command, "enter")
	assert.NotNil(t, m.encore)
}

// A visitor can read the Secrets, but not change them.
func TestSecretsAreReadOnly(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":delete secret promises", "enter", "enter")
	assert.Equal(
		t,
		refused("secrets", "promises", "delete", "secrets")+` in the namespace "kube-system"`,
		dialogText(t, m),
	)

	press(m, "esc", ":secrets", "enter", "c")
	assert.Equal(t, "secret/admin-credentials has no URL.", m.flash)
}
