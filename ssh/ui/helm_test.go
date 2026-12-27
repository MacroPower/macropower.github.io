package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const helmUsage = " This command works here: helm upgrade RELEASE --set KEY=VALUE"

// A visitor finds every part of the command in the app.
func TestPuzzleClues(t *testing.T) {
	t.Parallel()

	m := start(t, 120, 36)
	press(m, ":pods", "enter", "d")

	text := strings.Join(screenLines(m), "\n")
	assert.Contains(t, text, `Helm release "coffee-operator"`, "the release")

	press(m, "esc", "enter")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "found no beans in .Values.beans", "the value")

	press(m, "ctrl+a", "/", "helm", "enter")
	assert.Equal(t, helmCommand, names(topAs[*table](t, m))[0], "the command")
	press(m, "enter")
	assert.Equal(t, "Error: no command"+helmUsage, dialogText(t, m), "the arguments")

	press(m, "esc", "0", ":delete jacob-1", "esc", ":pods", "enter", "/", "jacob", "enter", "d")
	assert.Contains(t, strings.Join(screenLines(m), "\n"), "Insufficient coffee", "what waits for it")
}

func TestHelmUpgrade(t *testing.T) {
	t.Parallel()

	for _, args := range []string{
		"--set beans=1", "--set beans=250", "--set beans=0.5", "--set beans=.5", "--set beans=1.",
		"--set beans=+1", "--set beans=1e3", "--set=beans=1", `--set "beans=1"`,
		"--set beans=99999999999999999999999999", "-n kube-system --set beans=1", "--set beans=1 --namespace=kube-system",
	} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()

			m := start(t, 120, 36)
			press(m, "1", ":")

			before := m.kube.pods
			press(m, "helm upgrade coffee-operator "+args, "enter")
			fits(t, m, "upgrade")
			assert.Equal(t, []string{"home", "pods"}, crumbs(m))
			assert.Equal(t, `Release "coffee-operator" has been upgraded. Happy Helming!`, m.flash)

			settle(t, m)

			for a := range apps {
				assert.Equal(t, running, m.kube.pods[a].status, a)
				assert.Equal(t, a == coffeeOperator, m.kube.pods[a].name != before[a].name, a)
			}

			assert.Equal(t, "jacob-1", m.kube.pods[jacob].name)

			// Neither another upgrade nor a wrong one breaks the pods again.
			solved := m.kube.pods
			for _, value := range []string{"2", "0", "none"} {
				press(m, ":helm upgrade coffee-operator --set beans="+value, "enter", "esc")
				settle(t, m)
				assert.Equal(t, solved, m.kube.pods, value)
			}

			// The coffee remains when the visitor deletes both pods.
			press(m, ":delete "+solved[coffeeOperator].name, "enter", "enter", ":delete jacob-1", "enter", "enter")
			settle(t, m)
			assert.Equal(t, running, m.kube.pods[coffeeOperator].status)
			assert.Equal(t, running, m.kube.pods[jacob].status)
			assert.Equal(t, "jacob-2", m.kube.pods[jacob].name)
		})
	}
}

// The upgrade works in every status that the pods can have.
func TestHelmUpgradeDuringADeletion(t *testing.T) {
	t.Parallel()

	for steps := range 4 {
		for _, a := range []app{coffeeOperator, jacob} {
			m := start(t, 80, 24)
			m.kube.remove(a)

			for range steps {
				advance(m)
			}

			press(m, ":helm upgrade coffee-operator --set beans=1", "enter")
			settle(t, m)

			for a, status := range statuses(m) {
				assert.Equal(t, running, status, "%s after %d steps", a, steps)
			}
		}
	}
}

func TestHelmErrors(t *testing.T) {
	t.Parallel()

	const (
		upgradeFailed = "Error: UPGRADE FAILED: "
		schema        = upgradeFailed + "values don't meet the specifications of the schema(s) " +
			"in the following chart(s): coffee-operator: - "
	)

	for args, want := range map[string]string{
		"":                                          "Error: no command",
		"install coffee":                            `Error: unknown command "install" for "helm"`,
		"upgrade":                                   `Error: "helm upgrade" requires a release`,
		"upgrade --set beans=1":                     `Error: "helm upgrade" requires a release`,
		"upgrade tea --set beans=1":                 upgradeFailed + `"tea" has no deployed releases`,
		"upgrade coffee-operator":                   "Error: no value to change, use --set",
		"upgrade coffee-operator x":                 `Error: unexpected argument "x"`,
		"upgrade x --force":                         "Error: unknown flag: --force",
		"upgrade x --set":                           "Error: flag needs an argument: --set",
		"upgrade x -n default":                      `Error: this app has only the namespace "kube-system"`,
		"upgrade coffee-operator --set beans":       `Error: failed parsing --set data: key "beans" has no value`,
		"upgrade coffee-operator --set beans=":      `Error: failed parsing --set data: key "beans" has no value`,
		"upgrade coffee-operator --set tea=1":       schema + "(root): Additional property tea is not allowed",
		"upgrade coffee-operator --set beans=0":     schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=0.00":  schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=+0":    schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=.0":    schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=0e5":   schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=.":     schema + "beans: Invalid type. Expected: number, given: string",
		"upgrade coffee-operator --set beans=-1":    schema + "beans: Must be greater than 0",
		"upgrade coffee-operator --set beans=lots":  schema + "beans: Invalid type. Expected: number, given: string",
		"upgrade coffee-operator --set beans=1cup":  schema + "beans: Invalid type. Expected: number, given: string",
		"upgrade coffee-operator --set beans=1,x=2": schema + "beans: Invalid type. Expected: number, given: string",
	} {
		t.Run(args, func(t *testing.T) {
			t.Parallel()

			m := start(t, 60, 20)
			before := m.kube.pods

			// A second error replaces the first one.
			press(m, ":pods", "enter", ":helm x", "enter", ":helm "+args, "enter")
			fits(t, m, args)
			assert.Equal(t, []string{"home", "pods", "helm"}, crumbs(m))
			assert.Equal(t, want+helmUsage, dialogText(t, m))
			assert.Contains(t, strings.Join(screenLines(m), "\n"), "<esc> Close")
			settle(t, m)
			assert.Equal(t, before, m.kube.pods)
		})
	}
}
