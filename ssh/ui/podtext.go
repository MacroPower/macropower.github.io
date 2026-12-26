package ui

import (
	"fmt"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
)

var (
	podAbout = [apps]string{
		coffeeOperator: "Turns beans into coffee, and keeps the node supplied.",
		coredns:        "Looks up every name in the cluster, and takes the blame for everything else.",
		etcd:           "Stores this whole site, on a disk that has seen better days.",
		jacob:          "Writes the posts. Does not start without coffee.",
		scheduler:      "Finds a node for each pod, when a node has what the pod needs.",
	}

	podImage = [apps]string{
		coffeeOperator: "registry.example.com/coffee-operator:v0.4.18",
		coredns:        "registry.example.com/coredns:v1.14.0",
		etcd:           "registry.example.com/etcd:v3.6.6",
		jacob:          "registry.example.com/jacob:latest",
		scheduler:      "registry.example.com/kube-scheduler:v1.35.0",
	}
)

// podEvents are the events that kubectl describe shows for the pod of a.
func podEvents(c *cluster, a app) []string {
	p := c.pods[a]
	if p.was == pending {
		return []string{"Warning FailedScheduling: " + noCoffee + " The " + coffeeOperator.String() + " supplies it."}
	}

	var out []string

	if a == coffeeOperator {
		out = append(out, fmt.Sprintf("Normal Deployed: Helm release %q, revision %d", a, p.revision))
	}

	if p.was == failed || p.was == crashLoop {
		out = append(
			out,
			fmt.Sprintf("Warning BackOff: Back-off restarting failed container %s. "+
				"Its values come from the Helm release.", a),
		)
	}

	out = append(out, fmt.Sprintf("Normal Scheduled: Assigned %s/%s to %s", namespace, p.name, nodeName))

	switch p.status {
	case creating:
		out = append(out, fmt.Sprintf("Normal Pulling: Pulling image %q", podImage[a]))
	case terminating:
		out = append(out, "Normal Killing: Stopping container "+a.String())
	default:
		out = append(out, "Normal Started: Started container "+a.String())
	}

	return out
}

// podLogs returns the logs of p, which is or was the pod of a. A pod that stops
// before its container started has none.
func podLogs(c *cluster, a app, p pod, s *content.Site) []string {
	switch p.was {
	case pending:
		return []string{"Error from server (BadRequest): pod " + p.name + " does not have a host assigned"}
	case creating:
		return []string{fmt.Sprintf(
			"Error from server (BadRequest): container %q in pod %q is waiting to start: %s", a, p.name, creating,
		)}
	}

	var out []string

	switch a { //nolint:exhaustive // The last constant counts the apps.
	case coffeeOperator:
		out = operatorLogs(p)
	case coredns:
		out = []string{
			".:53",
			"CoreDNS-1.14.0",
			"[INFO] plugin/ready: Still waiting on: someone to blame",
			"[ERROR] plugin/errors: " + s.Host + ". A: i/o timeout",
			"[INFO] plugin/blame: It is not DNS. Checking the network.",
			"[INFO] plugin/blame: The network is fine. Checking the firewall.",
			"[INFO] plugin/blame: The firewall is fine. Checking the app.",
			"[INFO] plugin/blame: The app is fine.",
			"[INFO] plugin/blame: It was DNS.",
		}

	case etcd:
		out = []string{
			`{"level": "info", "msg": "ready to serve client requests"}`,
			fmt.Sprintf(`{"level": "info", "msg": "stored %s", "posts": %d, "projects": %d}`,
				s.Host, len(s.Posts), len(s.Projects)),
			`{"level": "warn", "msg": "slow fdatasync", "took": "2.3s", "expected-duration": "1s"}`,
			`{"level": "warn", "msg": "apply request took too long", "took": "4.1s", "expected-duration": "100ms"}`,
			`{"level": "warn", "msg": "the disk is slow", "advice": "buy a faster disk"}`,
			`{"level": "warn", "msg": "the disk is still slow", "advice": "ask again, more politely"}`,
		}

	case jacob:
		out = []string{
			"Good morning.",
			"Coffee found. Thank you, whoever you are.",
			"Reading the backlog.",
			"Closing the backlog.",
			"Writing a post about the backlog.",
		}

	case scheduler:
		out = schedulerLogs(c)
	}

	if p.status == terminating && p.was == running {
		out = append(out, "Received SIGTERM, shutting down")
	}

	return out
}

// operatorLogs hold the first clue of the puzzle. They name the value that is
// wrong, and podEvents name the Helm release that sets it.
func operatorLogs(p pod) []string {
	out := []string{
		"INFO Starting " + coffeeOperator.String(),
		"INFO Water: hot",
		"INFO Grinder: ready",
	}

	if p.beans == noBeans {
		return append(
			out,
			"ERROR Beans: found no beans in .Values.beans",
			"ERROR Cannot make coffee without beans, exiting",
		)
	}

	return append(
		out,
		"INFO Beans: found "+cut(p.beans, 12),
		"INFO Brewing",
		"INFO Node "+nodeName+" has enough coffee",
	)
}

func schedulerLogs(c *cluster) []string {
	name := namespace + "/" + c.pods[jacob].name
	now := c.clock().UTC()
	at := func(ago time.Duration, format string, args ...any) string {
		return "I" + now.Add(-ago).Format("0102 15:04:05") + " schedule_one.go] " + fmt.Sprintf(format, args...)
	}
	out := []string{at(time.Minute, `"Attempting to schedule pod" pod=%q`, name)}

	if c.pods[jacob].was == pending {
		return append(
			out,
			at(time.Minute, `"Unable to schedule pod; no fit" pod=%q err=%q`, name, noCoffee),
			at(30*time.Second, `"Checked every cupboard on the node" node=%q coffee=0`, nodeName),
			at(0, `"Waiting for coffee" from=%q`, coffeeOperator),
		)
	}

	return append(
		out,
		at(time.Second, `"Successfully bound pod to node" pod=%q node=%q`, name, nodeName),
		at(0, `"No more pods to schedule. Taking a coffee break."`),
	)
}
