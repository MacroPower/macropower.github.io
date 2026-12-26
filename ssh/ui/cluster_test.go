package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// advance ends the delay of each pod that waits for one, as the timers do.
func advance(m *model) {
	pods := m.kube.pods // one step can change another pod
	for _, p := range &pods {
		m.Update(podDue{name: p.name, status: p.status})
	}
}

// settle advances until no pod changes.
func settle(t *testing.T, m *model) {
	t.Helper()

	for range 10 {
		before := m.kube.pods
		advance(m)

		if m.kube.pods == before {
			return
		}
	}

	require.Fail(t, "the pods do not settle")
}

func statuses(m *model) map[string]string {
	out := map[string]string{}
	for a, p := range &m.kube.pods {
		out[app(a).String()] = p.status
	}

	return out
}

func TestClusterStart(t *testing.T) {
	t.Parallel()

	m := start(t, 80, 24)
	want := map[string]string{
		"coffee-operator": crashLoop, "coredns": running, "etcd": running, "jacob": pending, "kube-scheduler": running,
	}
	assert.Equal(t, want, statuses(m))
	assert.Equal(t, "jacob-1", m.kube.pods[jacob].name)

	settle(t, m)
	assert.Equal(t, want, statuses(m), "nothing changes until the visitor changes it")
}

func TestDeletedPodReturns(t *testing.T) {
	t.Parallel()

	tcs := map[app][]string{
		coredns:        {terminating, creating, running},
		etcd:           {terminating, creating, running},
		scheduler:      {terminating, creating, running},
		coffeeOperator: {terminating, creating, failed, crashLoop},
		jacob:          {terminating, pending},
	}
	for a, want := range tcs {
		t.Run(a.String(), func(t *testing.T) {
			t.Parallel()

			c := start(t, 80, 24).kube
			old := c.pods[a].name

			require.NotNil(t, c.remove(a))
			assert.Nil(t, c.remove(a), "a repeat starts no other timer")

			for i, status := range want {
				require.Equal(t, status, c.pods[a].status)
				assert.Equal(t, i == 0, c.pods[a].name == old, "a name at %s", status)

				cmd := c.step(podDue{name: c.pods[a].name, status: status})
				assert.Equal(t, i >= len(want)-2, cmd == nil, "a timer after %s", status)
			}

			assert.Equal(t, app(-1), c.find(old))
			assert.True(t, strings.HasPrefix(c.pods[a].name, c.replicaSet(a)+"-"))
		})
	}
}

// A timer of an earlier status does not cut a later one short.
func TestOldTimersDoNothing(t *testing.T) {
	t.Parallel()

	c := start(t, 80, 24).kube
	c.remove(coredns)

	first := podDue{name: c.pods[coredns].name, status: terminating}
	c.step(first)

	second := podDue{name: c.pods[coredns].name, status: creating}
	c.remove(coredns)

	before := c.pods
	for _, due := range []podDue{first, second} {
		assert.Nil(t, c.step(due))
	}

	assert.Equal(t, before, c.pods)
}

func TestPodSuffix(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}

	for n := range 20_000 {
		s := podSuffix(n)
		require.Len(t, s, 5)
		require.False(t, seen[s], "%s is new", s)

		seen[s] = true
	}
}

func TestSessionsHaveTheirOwnCluster(t *testing.T) {
	t.Parallel()

	m, other := start(t, 80, 24), start(t, 80, 24)
	before := other.kube.pods

	press(m, ":helm upgrade coffee-operator --set beans=1", "enter")
	settle(t, m)
	assert.Equal(t, before, other.kube.pods)
}
