package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// selectPod opens the pods and moves to the one of a.
func selectPod(m *model, a app) {
	press(m, ":pods", "enter")

	for range a {
		press(m, "down")
	}
}

func TestPodTexts(t *testing.T) {
	t.Parallel()

	logs := map[app]string{
		coffeeOperator: "found no beans in .Values.beans",
		coredns:        "It was DNS.",
		etcd:           "the disk is slow",
		jacob:          "pod jacob-1 does not have a host assigned",
		scheduler:      pendingReason,
	}
	for a, want := range logs {
		t.Run(a.String(), func(t *testing.T) {
			t.Parallel()

			m := start(t, 160, 45)
			selectPod(m, a)

			name := m.kube.pods[a].name
			require.Equal(t, name, m.top().resource().name)

			for key, crumb := range map[string]string{"enter": "logs", "d": "describe", "y": "yaml"} {
				press(m, key)
				fits(t, m, crumb)
				assert.Equal(t, []string{"home", "pods", crumb}, crumbs(m))
				assert.Contains(t, strings.Join(screenLines(m), "\n"), crumb+"(pod/"+name+")")

				if key == "enter" {
					assert.Contains(t, topAs[*reader](t, m).page.index.text, strings.ToLower(want))
				}

				press(m, "esc")
			}
		})
	}
}

// The YAML of a pod in each status has the layout of a Kubernetes pod.
func TestPodManifests(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)

	check := func() {
		for a := range apps {
			p, r := m.kube.pods[a], podResource(m.kube, a, m.site)

			for _, w := range []int{56, 76} {
				var got struct {
					APIVersion string `yaml:"apiVersion"`
					Kind       string `yaml:"kind"`
					Metadata   struct {
						Name      string            `yaml:"name"`
						Namespace string            `yaml:"namespace"`
						Labels    map[string]string `yaml:"labels"`
						Owners    []struct {
							Kind string `yaml:"kind"`
							Name string `yaml:"name"`
						} `yaml:"ownerReferences"`
					} `yaml:"metadata"`
					Spec struct {
						Containers []struct {
							Image string `yaml:"image"`
						} `yaml:"containers"`
					} `yaml:"spec"`
					Status struct {
						Phase      string `yaml:"phase"`
						Containers []struct {
							RestartCount int            `yaml:"restartCount"`
							State        map[string]any `yaml:"state"`
						} `yaml:"containerStatuses"`
						Conditions []struct {
							Message string `yaml:"message"`
						} `yaml:"conditions"`
					} `yaml:"status"`
				}

				src := plainText(strings.Join(r.yaml(w), "\n"))
				require.NoError(t, yaml.Unmarshal([]byte(src), &got), src)
				assert.Equal(t, "v1", got.APIVersion)
				assert.Equal(t, "Pod", got.Kind)
				assert.Equal(t, p.name, got.Metadata.Name)
				assert.Equal(t, namespace, got.Metadata.Namespace)
				assert.Equal(t, a.String(), got.Metadata.Labels["app"])
				require.Len(t, got.Metadata.Owners, 1)
				assert.Equal(t, "ReplicaSet", got.Metadata.Owners[0].Kind)
				assert.True(t, strings.HasPrefix(p.name, got.Metadata.Owners[0].Name+"-"), p.name)
				require.Len(t, got.Spec.Containers, 1)
				assert.Equal(t, podImage[a], got.Spec.Containers[0].Image)
				assert.Contains(t, []string{running, pending}, got.Status.Phase)

				if p.was == pending {
					require.Len(t, got.Status.Conditions, 1)
					assert.Equal(t, noCoffee, got.Status.Conditions[0].Message)
				} else {
					require.Len(t, got.Status.Containers, 1)
					assert.Equal(t, p.restarts, got.Status.Containers[0].RestartCount)
					assert.Len(t, got.Status.Containers[0].State, 1)
				}

				for _, l := range r.describe(w) {
					assert.LessOrEqual(t, width(l), w)
				}

				assert.Regexp(t, `Status: +`+p.status, plainText(strings.Join(r.describe(w), "\n")))
			}
		}
	}

	check()

	for a := range apps {
		m.kube.remove(a)
	}

	for range 5 {
		check()
		advance(m)
	}
}

func TestDeletePod(t *testing.T) {
	t.Parallel()

	for name, keys := range map[string][]string{
		"table": {"ctrl+k"}, "logs": {"enter", "ctrl+k"}, "describe": {"d", "ctrl+k"},
		"yaml": {"y", "ctrl+k"}, "command": {":delete", "enter"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			m := start(t, 160, 45)
			selectPod(m, coredns)

			old := m.top().resource().name
			press(m, keys...)
			assert.Equal(t, "Delete pod/"+old+"?", dialogText(t, m))
			press(m, "enter")
			assert.Equal(t, []string{"home", "pods"}, crumbs(m))
			assert.Equal(t, fmt.Sprintf("pod %q deleted", old), m.flash)
			assert.Regexp(t, old+` +0/1 +Terminating`, strings.Join(screenLines(m), "\n"))

			settle(t, m)
			fits(t, m, "after the deletion")

			now := m.top().resource().name
			assert.NotEqual(t, old, now, "the cursor remains on the row")

			assert.Regexp(t, now+` +1/1 +Running`, strings.Join(screenLines(m), "\n"))
			assert.NotContains(t, names(topAs[*table](t, m)), old)
		})
	}
}

// texts returns the logs, the description, and the YAML that the keys open for
// the pod of a. They come from the index of the search, so they are in lower case.
func texts(t *testing.T, m *model, a app) (string, string, string) {
	t.Helper()
	selectPod(m, a)

	var out [3]string

	for i, key := range []string{"enter", "d", "y"} {
		press(m, key)

		out[i] = topAs[*reader](t, m).page.index.text
	}

	return out[0], out[1], out[2]
}

// The logs, the description, and the YAML agree on what a pod did, also after
// its status changes.
func TestPodTextsInLaterStates(t *testing.T) {
	t.Parallel()

	const (
		upgrade = ":helm upgrade coffee-operator --set beans=7"
		sigterm = "received sigterm"
	)

	t.Run("creating", func(t *testing.T) {
		t.Parallel()

		m := start(t, 160, 45)
		m.kube.remove(coredns)
		advance(m)

		logs, describe, _ := texts(t, m, coredns)
		assert.Contains(t, logs, "is waiting to start: containercreating")
		assert.Contains(t, describe, "normal pulling")

		// Its container never starts.
		m.kube.remove(coredns)

		logs, _, manifest := texts(t, m, coredns)
		assert.Contains(t, logs, "is waiting to start: containercreating")
		assert.Contains(t, manifest, "phase: pending")
	})

	t.Run("running", func(t *testing.T) {
		t.Parallel()

		m := start(t, 160, 45)
		m.kube.remove(etcd)

		logs, describe, manifest := texts(t, m, etcd)
		assert.Contains(t, logs, sigterm)
		assert.Contains(t, describe, "normal killing")
		assert.Contains(t, manifest, "phase: running")
	})

	t.Run("without a node", func(t *testing.T) {
		t.Parallel()

		m := start(t, 160, 45)
		m.kube.remove(jacob)

		logs, describe, manifest := texts(t, m, jacob)
		assert.Equal(t, terminating, m.kube.pods[jacob].status)
		assert.Contains(t, logs, "pod jacob-1 does not have a host assigned")
		assert.NotContains(t, logs, "coffee found")
		assert.Regexp(t, `node: +<none>`, describe)
		assert.Regexp(t, `status: +terminating`, describe)
		assert.Contains(t, describe, "failedscheduling")
		assert.NotContains(t, describe, "normal ")
		assert.Contains(t, manifest, "phase: pending")
		assert.NotContains(t, manifest, "nodename")

		press(m, "esc")
		assert.Regexp(t, `jacob-1 +0/1 +Terminating +0 +<none>`, strings.Join(screenLines(m), "\n"))

		logs, _, _ = texts(t, m, scheduler)
		assert.Contains(t, logs, "unable to schedule pod")
		assert.NotContains(t, logs, "successfully bound")
	})

	t.Run("before the upgrade", func(t *testing.T) {
		t.Parallel()

		m := start(t, 160, 45)
		old := m.kube.pods[coffeeOperator]
		press(m, upgrade, "enter")
		require.Equal(t, old.name, m.kube.pods[coffeeOperator].name)

		logs, describe, manifest := texts(t, m, coffeeOperator)
		assert.Contains(t, logs, "found no beans")
		assert.NotContains(t, logs, "brewing")
		assert.NotContains(t, logs, sigterm, "the container already exited")
		assert.Contains(t, describe, "replicaset/"+old.owner)
		assert.Contains(t, describe, "revision 1")
		assert.Contains(t, manifest, "kind: replicaset name: "+old.owner+" ")
	})

	t.Run("after the upgrade", func(t *testing.T) {
		t.Parallel()

		m := start(t, 160, 45)
		old := m.kube.pods[coffeeOperator]
		press(m, upgrade, "enter")
		settle(t, m)

		logs, describe, _ := texts(t, m, coffeeOperator)
		assert.Contains(t, logs, "beans: found 7")
		assert.Contains(t, describe, "revision 2")
		assert.NotContains(t, describe, old.owner)

		logs, _, manifest := texts(t, m, jacob)
		assert.Contains(t, logs, "coffee found")

		pod := m.kube.pods[jacob]
		assert.True(t, pod.started.After(pod.created), "the pod waited before it ran")
		assert.Contains(t, manifest, strings.ToLower(`startedAt: "`+pod.started.UTC().Format(time.RFC3339)+`"`))

		logs, _, _ = texts(t, m, scheduler)
		assert.Contains(t, logs, "successfully bound pod to node")
	})
}

func TestPodRestarts(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	shows := func(n string) {
		t.Helper()

		r := podResource(m.kube, coffeeOperator, m.site)
		assert.Regexp(t, `Restarts: +`+n+`\n`, plainText(strings.Join(r.describe(76), "\n")))
	}
	shows("847")

	m.kube.remove(coffeeOperator)
	settle(t, m)
	shows("1")
}

// A deletion by name does not close a text about another pod.
func TestDeletePodFromAnotherText(t *testing.T) {
	t.Parallel()

	m := start(t, 160, 45)
	selectPod(m, etcd)
	press(m, "enter", ":delete "+m.kube.pods[coredns].name, "enter", "enter")
	assert.Equal(t, []string{"home", "pods", "logs"}, crumbs(m))
	assert.Equal(t, terminating, m.kube.pods[coredns].status)
}

// Only the content of the site and the changes other than a deletion need a
// right that the visitor does not have.
func TestPodsAcceptOnlyDeletes(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, "1", ":delete pod jacob-1", "enter", "enter")
	assert.Equal(t, []string{"home", "posts"}, crumbs(m), "the screen does not change")
	assert.Equal(t, terminating, m.kube.pods[jacob].status)
	advance(m)
	assert.Equal(t, "jacob-2", m.kube.pods[jacob].name)

	press(m, ":pods", "enter", ":edit", "enter")
	assert.Equal(t, refused("pods", m.kube.pods[coffeeOperator].name, "patch", "pods")+
		` in the namespace "kube-system"`, dialogText(t, m))
	press(m, "esc", ":scale", "enter")
	assert.Contains(t, dialogText(t, m), `cannot patch resource "pods/scale"`)
}

// A text about a pod can outlive the pod.
func TestDeletePodThatIsGone(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	selectPod(m, etcd)

	old := m.top().resource().name
	press(m, "d")
	m.kube.remove(etcd)
	advance(m)

	press(m, "ctrl+k", "enter")
	fits(t, m, "not found")
	assert.Equal(t, fmt.Sprintf("Error from server (NotFound): pods %q not found", old), dialogText(t, m))
	assert.Equal(t, creating, m.kube.pods[etcd].status)
}

func TestDeletedDNSBreaksTheHostName(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	shows := func(host string) {
		t.Helper()
		assert.Regexp(t, `^ Context: +`+host+` `, screenLines(m)[0])
		assert.True(t, strings.HasPrefix(m.View().WindowTitle, host+" "))
	}
	shows(m.site.Host)

	selectPod(m, coredns)
	press(m, "ctrl+k", "enter")
	shows(noHost)
	advance(m)
	shows(noHost)
	advance(m)
	shows(m.site.Host)
}

// The timer of a pod can end while a clip hides the app.
func TestPodsDuringClip(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	selectPod(m, coredns)
	press(m, "ctrl+k", "enter", ":rr", "enter")
	require.NotNil(t, m.encore)
	advance(m)
	advance(m)
	press(m, "x")
	assert.Equal(t, running, m.kube.pods[coredns].status)
}

func TestPodAgesPass(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	selectPod(m, etcd)
	press(m, "ctrl+k", "enter")
	settle(t, m)

	later := m.kube.pods[etcd].created.Add(42 * time.Second)
	m.kube.clock = func() time.Time { return later }

	press(m, "down")
	assert.Regexp(t, `etcd-.* 42s +│`, strings.Join(screenLines(m), "\n"))
}

func TestUptime(t *testing.T) {
	t.Parallel()

	for d, want := range map[time.Duration]string{
		1500 * time.Millisecond: "1s", 119 * time.Second: "119s", 2 * time.Minute: "2m", 3 * time.Hour: "3h",
		47 * time.Hour: "47h", 49 * time.Hour: "2d", 412 * 24 * time.Hour: "412d",
	} {
		assert.Equal(t, want, uptime(d))
	}
}

func TestPodHasNoURL(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":pods", "enter", "end", "c")
	assert.Equal(t, "pod/"+m.kube.pods[scheduler].name+" has no URL.", m.flash)
	assert.True(t, m.flashBad)
}
