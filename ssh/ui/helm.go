package ui

import (
	"fmt"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const helmCommand = "helm"

// helmNumber matches each value that can say how many beans the operator gets.
// Its groups are the sign and the digits before an exponent.
var helmNumber = regexp.MustCompile(`^([-+]?)(\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?$`)

// helm runs a helm command on the simulated cluster. The only one that works is
// an upgrade of the coffee-operator, which solves the puzzle of its pod.
func (m *model) helm(args string) tea.Cmd {
	// A shell removes the quotes.
	beans, problem := helmUpgrade(strings.Fields(strings.NewReplacer(`"`, "", "'", "").Replace(args)))
	if len(problem) == 0 {
		start := m.kube.upgrade(beans)
		m.open(podsView)

		return tea.Batch(start, m.say("Release %q has been upgraded. Happy Helming!", coffeeOperator))
	}

	m.leaveLists()
	m.push(&dialog{
		title: title{kind: helmCommand, count: -1}, keys: closeKeys(),
		text: func(w int) []string {
			var out []string

			for _, l := range problem {
				out = append(out, styled(sError, wrap(l, w))...)
			}

			return append(out, "", sText.Render("This command works here:"),
				sText.Render("helm upgrade RELEASE --set KEY=VALUE"))
		},
	})

	return nil
}

// helmUpgrade reads the arguments of a helm command. It returns the number of
// beans to set, or the lines of an error.
func helmUpgrade(args []string) (string, []string) {
	const upgradeFailed = "Error: UPGRADE FAILED: "

	if len(args) == 0 {
		return "", []string{"Error: no command"}
	}

	if args[0] != "upgrade" {
		return "", []string{fmt.Sprintf("Error: unknown command %q for %q", cut(args[0], 20), helmCommand)}
	}

	var names, sets []string

	for args = args[1:]; len(args) > 0; args = args[1:] {
		flag, value, joined := strings.Cut(args[0], "=")

		switch {
		case !strings.HasPrefix(flag, "-"):
			names = append(names, args[0])

			continue

		case flag != "--set" && flag != "-n" && flag != "--namespace":
			return "", []string{"Error: unknown flag: " + cut(flag, 20)}

		case !joined && len(args) == 1:
			return "", []string{"Error: flag needs an argument: " + flag}

		case !joined:
			args = args[1:]
			value = args[0]
		}

		switch {
		case flag == "--set":
			sets = append(sets, value)
		case value != namespace:
			return "", []string{fmt.Sprintf("Error: this app has only the namespace %q", namespace)}
		}
	}

	switch {
	case len(names) == 0:
		return "", []string{`Error: "helm upgrade" requires a release`}
	case names[0] != coffeeOperator.String():
		return "", []string{fmt.Sprintf("%s%q has no deployed releases", upgradeFailed, cut(names[0], 30))}
	case len(names) > 1:
		return "", []string{fmt.Sprintf("Error: unexpected argument %q", cut(names[1], 20))}
	case len(sets) == 0:
		return "", []string{"Error: no value to change, use --set"}
	}

	beans := ""

	for _, s := range sets {
		key, value, ok := strings.Cut(s, "=")
		number := helmNumber.FindStringSubmatch(value)
		problem := ""

		switch {
		case !ok || value == "":
			return "", []string{fmt.Sprintf("Error: failed parsing --set data: key %q has no value", cut(key, 20))}
		case key != "beans":
			problem = fmt.Sprintf("(root): Additional property %s is not allowed", cut(key, 20))
		case number == nil:
			problem = "beans: Invalid type. Expected: number, given: string"
		case number[1] == "-" || strings.Trim(number[2], "0.") == "":
			problem = "beans: Must be greater than 0"
		}

		if problem != "" {
			return "", []string{
				upgradeFailed + "values don't meet the specifications of the schema(s) in the following chart(s):",
				coffeeOperator.String() + ":",
				"- " + problem,
			}
		}

		beans = value
	}

	return beans, nil
}
