package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	mathrand "math/rand/v2"
)

// The limits of the container in worker/src/container.ts.
const (
	memory     = "256m"
	goMemLimit = "180MiB"
	cpus       = "1"
)

// readerImage reads the files of the cgroup, because the image of the server
// holds only the server.
const readerImage = "busybox:1.37"

// killedWait is the time that Docker gets to see that the server ended.
const killedWait = 5 * time.Second

// container is a running server.
type container struct {
	name string
	user string // the user that the server runs as
	addr string // the address of the server on this computer
}

// startContainer runs the image, with secret as its host key. The caller must
// remove the container.
func startContainer(ctx context.Context, image, secret string, sessions int) (*container, error) {
	addr, err := freeAddress(ctx)
	if err != nil {
		return nil, err
	}

	// Docker can fail to start a container that it created, and then it does not
	// print the ID. So remove needs a name.
	c := &container{name: "tui-load-" + strings.ToLower(rand.Text()[:8]), addr: addr}

	_, err = docker(ctx, []string{"SSH_HOST_KEY=" + secret},
		"run", "--detach", "--name", c.name,
		// Without the second flag, the container can use swap.
		"--memory", memory, "--memory-swap", memory,
		"--cpus", cpus,
		"--env", "SSH_HOST_KEY", "--env", "GOMEMLIMIT="+goMemLimit,
		"--publish", addr+":2222",
		image, "-max-sessions", strconv.Itoa(sessions),
	)
	if err == nil {
		c.user, err = docker(ctx, nil, "inspect", "--format", "{{.Config.User}}", c.name)
	}

	if err != nil {
		c.remove(context.WithoutCancel(ctx))

		return nil, err
	}

	return c, nil
}

// freeAddress returns an address of this computer that nothing listens on.
// Docker can choose the port itself, but it takes one of the ports that the
// kernel uses for outgoing connections. Rootless Docker with pasta does not
// forward those.
func freeAddress(ctx context.Context) (string, error) {
	var err error

	for range 20 {
		//nolint:gosec // Nobody gains anything from a guess.
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(20000+mathrand.IntN(10000)))

		var ln net.Listener

		ln, err = new(net.ListenConfig).Listen(ctx, "tcp", addr)
		if err == nil {
			_ = ln.Close()

			return addr, nil
		}
	}

	return "", fmt.Errorf("find a free port: %w", err)
}

// remove removes the container. It does not fail when the container is missing.
func (c *container) remove(ctx context.Context) {
	_, err := docker(ctx, nil, "rm", "--force", c.name)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load: %v\n", err)
	}
}

// logs returns the end of the logs of the server, or why Docker has none.
func (c *container) logs(ctx context.Context) string {
	// The server logs to the standard error.
	//nolint:gosec // The name is from startContainer.
	out, err := exec.CommandContext(ctx, "docker", "logs", "--tail", "10", c.name).CombinedOutput()
	if err != nil {
		return fmt.Sprintf("read logs: %v", err)
	}

	return strings.TrimSpace(string(out))
}

// killed reports whether the server ended because the kernel killed it for its
// memory.
func (c *container) killed(ctx context.Context) bool {
	wait, cancel := context.WithTimeout(ctx, killedWait)
	defer cancel()

	_, err := docker(wait, nil, "wait", c.name)
	if err != nil {
		return false // it still runs
	}

	out, err := docker(ctx, nil, "inspect", "--format", "{{.State.OOMKilled}}", c.name)

	return err == nil && out == "true"
}

// stats are the numbers of the cgroup of a container since its start.
type stats struct {
	peak  int64 // in bytes
	kills int   // how many processes the kernel killed for their memory
}

// stats reads the cgroup from a second container, because Docker can run on
// another computer or in a virtual machine. That container shares the
// processes of the server, so it finds the files of the server under /proc/1.
// Only the user of the server can open them there.
func (c *container) stats(ctx context.Context) (stats, error) {
	const dir = "/proc/1/root/sys/fs/cgroup/"

	out, err := docker(ctx, nil,
		"run", "--rm", "--network", "none", "--pid", "container:"+c.name, "--user", c.user,
		readerImage, "cat", dir+"memory.peak", dir+"memory.events",
	)
	if err != nil {
		return stats{}, fmt.Errorf("read the cgroup, which needs cgroup v2 and Linux 5.19 or later: %w", err)
	}

	return parseStats(out)
}

// parseStats reads the text of memory.peak, and then that of memory.events.
func parseStats(text string) (stats, error) {
	first, events, _ := strings.Cut(text, "\n")

	peak, err := strconv.ParseInt(first, 10, 64)
	if err != nil {
		return stats{}, fmt.Errorf("read memory.peak: %w", err)
	}

	for line := range strings.Lines(events) {
		n, ok := strings.CutPrefix(line, "oom_kill ")
		if !ok {
			continue
		}

		kills, err := strconv.Atoi(strings.TrimSpace(n))
		if err != nil {
			return stats{}, fmt.Errorf("read memory.events: %w", err)
		}

		return stats{peak: peak, kills: kills}, nil
	}

	return stats{}, errors.New("memory.events has no oom_kill")
}

// docker runs a command of Docker with additional environment variables, and
// returns what it prints.
func docker(ctx context.Context, env []string, args ...string) (string, error) {
	//nolint:gosec // The arguments are from the person who runs the command.
	cmd := exec.CommandContext(ctx, "docker", args...)

	cmd.Env = append(os.Environ(), env...)

	out, err := cmd.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}

		return "", fmt.Errorf("docker %s: %w", args[0], err)
	}

	return strings.TrimSpace(string(out)), nil
}
