package ui

import (
	"fmt"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
)

// namespace is the one namespace of the simulated cluster.
const namespace = "kube-system"

// podDelay is the time that a pod takes to stop, to start, or to crash.
const podDelay = 1500 * time.Millisecond

// The status of a pod, as kubectl get pods shows it. [pending] is another one.
const (
	running     = "Running"
	creating    = "ContainerCreating"
	terminating = "Terminating"
	failed      = "Error"
	crashLoop   = "CrashLoopBackOff"
)

// noBeans is the value of the Helm release that breaks the coffee-operator.
const noBeans = "0"

// app is a program in the cluster. A ReplicaSet runs one pod of it.
type app int

const (
	coffeeOperator app = iota
	coredns
	etcd
	jacob
	scheduler

	apps // the number of apps
)

func (a app) String() string {
	return [apps]string{"coffee-operator", "coredns", "etcd", "jacob", "kube-scheduler"}[a]
}

// pod is the one pod of an app. Its owner, beans, and revision are those of the
// cluster when the pod started, because an upgrade changes only later pods.
type pod struct {
	created  time.Time
	started  time.Time // when its container last started to run
	name     string
	owner    string // the name of its ReplicaSet
	status   string
	was      string // the last status other than terminating
	beans    string // only the coffee-operator reads it
	revision int
	restarts int
}

// cluster is the simulated Kubernetes cluster of one session. It holds one pod
// per app, so its size does not depend on how many pods the visitor deletes.
//
// The coffee-operator crashes until [cluster.upgrade] gives it beans. After it
// runs, the node has enough coffee for the pod of jacob, which waits until then.
type cluster struct {
	clock    func() time.Time
	release  func() secretValue // the Helm release of the coffee-operator
	born     time.Time          // when the cluster started
	released time.Time          // when Helm made the release
	beans    string             // a value of the Helm release of the coffee-operator
	pods     [apps]pod
	revision int   // of that release
	made     int   // how many pods the cluster made
	jacobs   int   // how many of them were pods of jacob
	synced   int64 // see [model.syncPods]
	fixed    bool  // whether beans is greater than zero
	coffee   bool  // whether the node has enough coffee
	changed  bool  // whether a pod changed after the last sync
}

// podDue arrives when the pod with a name has had a status for [podDelay].
type podDue struct{ name, status string }

// newCluster returns a cluster in which time runs on from now.
func newCluster(now time.Time) *cluster {
	const day = 24 * time.Hour

	began := time.Now()
	c := &cluster{
		clock: func() time.Time { return now.Add(time.Since(began)) },
		beans: noBeans, revision: 1, release: firstRelease,
		born: now.Add(-412 * day), released: now.Add(-3 * day),
	}

	for a := range apps {
		p := c.newPod(a)
		p.status, p.created = running, c.born

		switch a {
		case coffeeOperator:
			p.status, p.created, p.restarts = crashLoop, c.released, 847
		case jacob:
			p.status, p.created = pending, now.Add(-3*day)
		case coredns:
			p.created = now.Add(-41 * day)
		default:
			// The others are as old as the cluster.
		}

		p.was, p.started = p.status, p.created
		c.pods[a] = p
	}

	return c
}

// newPod returns a pod that starts now. Its name is new in this cluster. The
// pods of jacob have a number in place of a random suffix.
func (c *cluster) newPod(a app) pod {
	c.made++
	owner := c.replicaSet(a)
	p := pod{
		created: c.clock(), name: owner + "-" + podSuffix(c.made), owner: owner,
		status: creating, was: creating, beans: c.beans, revision: c.revision,
	}

	if a == jacob {
		c.jacobs++
		p.name = fmt.Sprintf("%s-%d", a, c.jacobs)

		if !c.coffee {
			p.status, p.was = pending, pending
		}
	}

	return p
}

// replicaSet is the name of the ReplicaSet that makes the next pod of a. An upgrade
// to a chart that works creates another one for the coffee-operator.
func (c *cluster) replicaSet(a app) string {
	hash := [apps]string{"6b8f7d5c94", "5d78c9869d", "7c4d8b6f9f", "", "58f7c6d4b9"}[a]

	switch {
	case a == jacob:
		return a.String()
	case a == coffeeOperator && c.fixed:
		hash = "84c9bf6d77"
	}

	return a.String() + "-" + hash
}

// podSuffix returns the end of the name of the nth pod. Kubernetes uses the
// same characters, which do not spell words. A suffix repeats only after 27^5 pods.
func podSuffix(n int) string {
	const chars = "bcdfghjklmnpqrstvwxz2456789"

	// The factor and the number of characters have no common divisor.
	x := 7654321 * n
	out := make([]byte, 5)

	for i := range out {
		out[i] = chars[x%len(chars)]
		x /= len(chars)
	}

	return string(out)
}

// find returns the app of the pod with a name, or -1.
func (c *cluster) find(name string) app {
	return app(slices.IndexFunc(c.pods[:], func(p pod) bool { return p.name == name }))
}

// set changes the status of the pod of a. The command that it returns moves the
// pod on when the status does not last.
func (c *cluster) set(a app, status string) tea.Cmd {
	p := &c.pods[a]
	p.status, c.changed = status, true

	if status != terminating {
		p.was = status
	}

	if status == running {
		p.started = c.clock()
	}

	switch status {
	case creating, terminating, failed:
		due := podDue{name: p.name, status: status}

		return tea.Tick(podDelay, func(time.Time) tea.Msg { return due })

	default:
		return nil
	}
}

// remove deletes the pod of a, and its ReplicaSet makes another one later. A
// repeat does nothing, so each pod waits for one timer at most.
func (c *cluster) remove(a app) tea.Cmd {
	if c.pods[a].status == terminating {
		return nil
	}

	return c.set(a, terminating)
}

// step moves a pod on to its next status. It ignores a timer of a pod that the
// cluster replaced or that has another status by now.
func (c *cluster) step(due podDue) tea.Cmd {
	a := c.find(due.name)
	if a < 0 || c.pods[a].status != due.status {
		return nil
	}

	switch {
	case due.status == terminating:
		c.pods[a] = c.newPod(a)

		return c.set(a, c.pods[a].status)

	case due.status == failed:
		c.pods[a].restarts++

		return c.set(a, crashLoop)

	case due.status != creating:
		return nil

	case a == coffeeOperator && !c.fixed:
		return c.set(a, failed)

	case a == coffeeOperator:
		c.coffee = true
		c.set(a, running)

		if c.pods[jacob].status == pending {
			return c.set(jacob, creating)
		}

		return nil

	default:
		return c.set(a, running)
	}
}

// upgrade sets the beans of the coffee-operator, which must be more than zero.
// The first upgrade replaces the pod that crashes.
func (c *cluster) upgrade(beans string) tea.Cmd {
	c.beans, c.changed = beans, true
	c.revision++
	revision := c.revision
	c.released = c.clock()
	c.release = sync.OnceValue(func() secretValue { return releaseValue(beans, revision) })

	if c.fixed {
		return nil
	}

	c.fixed = true

	return c.remove(coffeeOperator)
}

// resolves reports whether the cluster can look up host names.
func (c *cluster) resolves() bool { return c.pods[coredns].status == running }
