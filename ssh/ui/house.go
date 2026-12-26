package ui

import (
	"strings"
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

	// Every draw of the wide header shows the same house.
	houseLines = [headerRows]string{
		houseLine(0), houseLine(1), houseLine(2), houseLine(3), houseLine(4), houseLine(5),
	}
)

func paintColor(c byte) style {
	switch c {
	case 'Y': // roof
		return sKey
	case 'M': // smoke
		return fg(gray3).bold()
	case 'R': // chimney and step
		return fg(red).bold()
	case 'C': // siding
		return fg(cyan).bold()
	default: // window and door frames
		return fg(orange).bold()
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
