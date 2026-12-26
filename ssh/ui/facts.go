package ui

import (
	"cmp"
	"fmt"
	"strings"
	"time"

	"github.com/MacroPower/macropower.github.io/ssh/content"
	"github.com/MacroPower/macropower.github.io/ssh/visitor"
)

// fact is a row of the first column of the wide header.
type fact struct{ label, value string }

// contextLabel is the label of the fact that holds the name of the site.
const contextLabel = "Context:"

// headerFacts returns the rows for the facts that the app knows, at most
// [headerRows]. The round trip arrives last, so it is the last row and does
// not move the others.
func headerFacts(s *content.Site, v visitor.Facts, trip visitor.RoundTrip) []fact {
	client := v.Client
	if term := terminalName(v.Terminal); client != "" && term != "" {
		client += ", " + term
	} else {
		client = cmp.Or(client, term)
	}

	// Some names end with the domain of their author.
	kex, _, _ := strings.Cut(v.KeyExchange, "@")

	all := [headerRows]fact{
		{contextLabel, s.Host},
		{"Owner:", s.Name},
		{"User:", v.User},
		{"Client:", client},
		{"Kex:", kex},
		{"RTT:", tripText(trip)},
	}

	out := make([]fact, 0, len(all))
	for _, f := range all {
		// A value can hold only characters without a width.
		if width(f.value) > 0 {
			out = append(out, fact{label: f.label, value: cut(f.value, viewsAt-factsAt-11)})
		}
	}

	return out
}

// terminalName shortens the value of TERM, so that it fits beside the client.
func terminalName(term string) string {
	term = strings.TrimSuffix(term, "-256color")

	switch term {
	case "xterm-ghostty", "xterm-kitty":
		return strings.TrimPrefix(term, "xterm-")
	default:
		return term
	}
}

func tripText(trip visitor.RoundTrip) string {
	d := time.Duration(trip)

	switch {
	case d <= 0:
		return ""
	case d < time.Millisecond:
		return "<1ms"
	default:
		return fmt.Sprintf("%dms", d.Round(time.Millisecond).Milliseconds())
	}
}
