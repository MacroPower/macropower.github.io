package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestManifests(t *testing.T) {
	t.Parallel()

	site, err := loadSite()
	require.NoError(t, err)

	seen := map[string]bool{}

	for _, view := range views[1:] {
		for _, r := range newTable(view, site, today).rows {
			path := view + "/" + r.res.path()
			assert.False(t, seen[path], "%s has a name of its own", path)

			seen[path] = true

			t.Run(path, func(t *testing.T) {
				t.Parallel()

				for _, w := range []int{56, 76} {
					src := plainText(strings.Join(r.res.yaml(w), "\n"))

					var got struct {
						APIVersion string `yaml:"apiVersion"`
						Kind       string `yaml:"kind"`
						Metadata   struct {
							Name string `yaml:"name"`
						} `yaml:"metadata"`
						Spec map[string]any `yaml:"spec"`
					}

					require.NoError(t, yaml.Unmarshal([]byte(src), &got), src)
					assert.Equal(t, "jacobcolvin.com/v1", got.APIVersion)
					assert.Equal(t, r.res.kind, got.Kind)
					assert.Equal(t, r.res.name, got.Metadata.Name)
					assert.NotEmpty(t, got.Spec)

					if d, ok := got.Spec["description"]; ok {
						assert.Equal(t, strings.Join(strings.Fields(r.res.about), " "), d)
					}

					text := plainText(strings.Join(r.res.describe(w), "\n"))
					assert.Contains(t, text, r.res.kind)

					for _, l := range r.res.describe(w) {
						assert.LessOrEqual(t, width(l), w)
					}
				}
			})
		}
	}
}

func TestYAMLScalar(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"plain text": "plain text", "": `""`, "yes": `"yes"`, "2026": `"2026"`, "a: b": `"a: b"`, "a #b": `"a #b"`,
	} {
		assert.Equal(t, want, yamlScalar(in))
	}
}
