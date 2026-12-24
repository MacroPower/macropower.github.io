package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const houseWidth = 15

// house is the logo in the wide header. Each letter of paint colors the
// character at the same place.
var (
	house = [headerRows]string{
		`        /\     `,
		`    _  /  \    `,
		`   |_|/ () \   `,
		`    |/______\  `,
		`    /|[]  _ |\ `,
		`     |___|_||  `,
	}
	paint = [headerRows]string{
		`        YY     `,
		`    M  Y  Y    `,
		`   RRRY OO Y   `,
		`    RYCCCCCCY  `,
		`    YCOO  O CY `,
		`     CCCCOROC  `,
	}
)

func paintColor(c byte) lipgloss.Style {
	switch c {
	case 'Y': // roof
		return sKey
	case 'M': // smoke
		return fg(gray3).Bold(true)
	case 'R': // chimney and step
		return fg(red).Bold(true)
	case 'C': // siding
		return fg(cyan).Bold(true)
	default: // window and door frames
		return fg(orange).Bold(true)
	}
}

func houseLine(i int) string {
	var b strings.Builder

	for x := range houseWidth {
		if house[i][x] == ' ' {
			b.WriteByte(' ')
		} else {
			b.WriteString(paintColor(paint[i][x]).Render(house[i][x : x+1]))
		}
	}

	return b.String()
}
