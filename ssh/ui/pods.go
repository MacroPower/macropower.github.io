package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

const (
	podsView = "pods"
	podKind  = "Pod"
)

// nodeName is the only node of the simulated cluster.
const nodeName = "kitchen-0"

// noHost replaces the name of the site in the header and in the title of the
// window when the cluster cannot look up names.
const noHost = "SERVFAIL"

// noCoffee is why the scheduler does not place the pod of jacob.
const noCoffee = "0/1 nodes are available: 1 " + pendingReason + "."

// podsTable lists the pods as they are now.
func podsTable(c *cluster, s *content.Site) *table {
	t := &table{
		kind: podsView, scope: namespace, verb: "Logs", noun: [2]string{"pod", "pods"},
		cols: []column{
			{title: "NAME", least: 28},
			{title: "READY", drop: 2},
			{title: "STATUS"},
			{title: "RESTARTS", right: true, drop: 1},
			{title: "NODE", wide: 12, drop: extra},
			{title: "AGE", right: true, wide: 6, age: true},
		},
	}
	now := c.clock()

	for a := range apps {
		p := c.pods[a]
		ready, node := "0/1", nodeName

		if p.status == running {
			ready = "1/1"
		}

		if p.was == pending {
			node = none
		}

		t.add(
			podResource(c, a, s),
			word(p.name), word(ready), word(p.status), number(p.restarts), word(node),
			cell{text: uptime(now.Sub(p.created)), num: -float64(p.created.UnixNano())},
		)
	}

	return t
}

// uptime formats an age with the unit that suits it, because a pod can be a few
// seconds old. Kubectl does the same.
func uptime(d time.Duration) string {
	switch {
	case d < 2*time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < 3*time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// syncPods shows the pods as they are now in the open table of them. It does
// nothing until a pod or an age can differ, because it runs for every event.
func (m *model) syncPods() {
	for _, s := range m.stack {
		t, ok := s.(*table)
		if !ok || t.kind != podsView {
			continue
		}

		now := m.kube.clock().Unix()
		if m.kube.changed || m.kube.synced != now {
			m.kube.changed, m.kube.synced = false, now
			t.keepRow(func() { t.rows = podsTable(m.kube, m.site).rows })
		}
	}
}

// host is the name of the site, or an error when the cluster cannot look it up.
func (m *model) host() string {
	if !m.kube.resolves() {
		return noHost
	}

	return m.site.Host
}

// deletePod deletes the pod that r shows, and closes the text about it.
func (m *model) deletePod(r *resource) tea.Cmd {
	a := m.kube.find(r.name)
	if a < 0 {
		m.push(&dialog{
			title: title{kind: deleteCommand, scope: r.path(), count: -1}, keys: closeKeys(),
			text: func(w int) []string {
				return styled(sError, wrap(fmt.Sprintf("Error from server (NotFound): pods %q not found", r.name), w))
			},
		})

		return nil
	}

	for {
		t, ok := m.top().(*reader)
		if !ok || t.res == nil || t.res.kind != podKind || t.res.name != r.name {
			break
		}

		m.pop()
	}

	return tea.Batch(m.kube.remove(a), m.say("pod %q deleted", r.name))
}

// podResource describes the pod of a as it is now. It does not change with the
// pod.
func podResource(c *cluster, a app, s *content.Site) *resource {
	p, now := c.pods[a], c.clock()
	bad := p.status == pending || p.status == failed || p.status == crashLoop

	restarts := fmt.Sprintf("%d restarts", p.restarts)
	if p.restarts == 1 {
		restarts = "1 restart"
	}

	r := &resource{
		kind: podKind, api: "v1", name: p.name, title: p.name, about: podAbout[a], bad: bad,
		sub:   []string{p.status, restarts, uptime(now.Sub(p.created)) + " old"},
		notes: podEvents(c, a),
		logs:  func() []string { return podLogs(c, a, p, s) },
	}

	r.fields = []field{
		{label: "Namespace", path: "metadata.namespace", str: namespace},
		{path: "metadata.creationTimestamp", str: p.created.UTC().Format(time.RFC3339)},
		{label: "App", path: "metadata.labels.app", str: a.String()},
	}
	if a == coffeeOperator {
		r.fields = append(r.fields,
			field{label: "Managed by", path: "metadata.labels.heritage", str: "Helm"},
			field{label: "Release", path: "metadata.labels.release", str: a.String()},
		)
	}

	container := []field{{path: "name", str: a.String()}, {path: "image", str: podImage[a]}}
	if a == jacob {
		container = append(container, field{path: "resources.requests.coffee", str: "1"})
	}

	r.fields = append(r.fields,
		field{label: "Controlled by", str: "ReplicaSet/" + p.owner},
		field{path: "metadata.ownerReferences", kind: itemsField, items: [][]field{{
			{path: "apiVersion", str: "apps/v1"}, {path: "kind", str: "ReplicaSet"}, {path: "name", str: p.owner},
		}}},
		field{label: "Image", str: podImage[a]},
		field{path: "spec.containers", kind: itemsField, items: [][]field{container}},
	)

	if a == jacob {
		r.fields = append(r.fields, field{label: "Requests", str: "coffee: 1"})
	}

	r.fields = append(r.fields, podStatus(a, p)...)
	r.fields = append(r.fields, field{label: "Events", list: r.notes, kind: paragraphField})

	return r
}

// podStatus are the fields that change when a pod starts or crashes. As in
// Kubernetes, the phase in the YAML is not the status that kubectl shows. A pod
// that stops keeps its phase.
func podStatus(a app, p pod) []field {
	if p.was == pending {
		return []field{
			{label: "Node", str: none},
			{label: "Status", str: p.status},
			{path: "status.phase", str: pending},
			{label: "Reason", str: pendingReason},
			{label: "Message", str: noCoffee},
			{path: "status.conditions", kind: itemsField, items: [][]field{{
				{path: "type", str: "PodScheduled"},
				{path: "status", str: "False"},
				{path: "reason", str: "Unschedulable"},
				{path: "message", str: noCoffee},
			}}},
		}
	}

	phase := running
	state := field{path: "state.running.startedAt", str: p.started.UTC().Format(time.RFC3339)}

	switch p.was {
	case creating:
		phase = pending
		state = field{path: "state.waiting.reason", str: creating}

	case crashLoop:
		state = field{path: "state.waiting.reason", str: crashLoop}
	case failed:
		state = field{path: "state.terminated.reason", str: failed}
	}

	return []field{
		{label: "Node", path: "spec.nodeName", str: nodeName},
		{label: "Status", str: p.status},
		{path: "status.phase", str: phase},
		{label: "Restarts", str: fmt.Sprint(p.restarts)},
		{path: "status.containerStatuses", kind: itemsField, items: [][]field{{
			{path: "name", str: a.String()},
			{path: "restartCount", num: p.restarts, kind: numberField},
			state,
		}}},
	}
}

func logsReader(r *resource) *reader {
	lines := r.logs()

	return &reader{
		kind: logsKind, title: title{kind: "logs", scope: r.path(), count: -1}, name: "logs", res: r,
		build: func(w, _ int) page {
			var out []string

			for _, l := range lines {
				st := sText
				if strings.Contains(l, "ERROR") || strings.HasPrefix(l, "Error") {
					st = sError
				}

				for i, part := range wrap(l, w-2) {
					if i > 0 {
						part = blanks(2) + part
					}

					out = append(out, st.Render(part))
				}
			}

			return newPage(out, nil)
		},
	}
}
