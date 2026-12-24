package ui

import (
	"math"
	"strconv"
	"time"

	"charm.land/lipgloss/v2"
)

// columns lays out the rows of a [panel] that is w columns wide inside its
// frame. It returns the header and a function that draws a row.
type columns func(rows []*resource, w int) (*row, func(*resource) *row)

func longest(rows []*resource, f func(*resource) string) int {
	n := 0
	for _, r := range rows {
		n = max(n, width(f(r)))
	}

	return n
}

func nameOf(r *resource) string { return r.name }

func labelOf(r *resource) string { return r.label }

func addressOf(r *resource) string { return address(r.url) }

func titleOf(r *resource) string { return r.title }

// postRest is the width of a row of posts without its title.
const postRest = 20

func postColumns(now time.Time) columns {
	return func(_ []*resource, w int) (*row, func(*resource) *row) {
		draw := func(st lipgloss.Style, name, read, age string) *row {
			r := &row{}
			r.put(1, st, cut(name, w-postRest))
			r.right(w-12, st, read)
			r.right(w-3, st, age)

			return r
		}

		head := draw(sStrong, "TITLE", "READ", "AGE")
		head.put(head.x, sSort, arrow(false))

		return head, func(r *resource) *row { return draw(sRow, r.title, minutes(r.post), age(r.post.Date, now)) }
	}
}

const (
	block = "▆" // one column of a bar
	dot   = "·" // a year in the timeline
)

// starColumns shows a bar for the stars of each project. The first project has
// the most stars and the longest bar.
func starColumns(rows []*resource, w int) (*row, func(*resource) *row) {
	// The name takes half of a narrow panel and less of a wide one.
	name := min((w+2)/2, max(20, (w-6)/2), longest(rows, nameOf)+1)

	gap := 1
	if w >= 48 {
		gap = 3
	}

	bar := float64(w - 7 - gap - name)

	head := &row{}
	head.put(1, sStrong, "NAME")
	head.right(w-3, sStrong, "STARS")
	head.put(head.x, sSort, arrow(true))

	return head, func(r *resource) *row {
		n := float64(r.project.Stars) / float64(max(1, rows[0].project.Stars)) * bar
		length := max(min(1, r.project.Stars), int(math.Round(n))) // 0 only for a project without stars

		out := &row{}
		out.put(1, sRow, cut(r.name, name))
		out.gauge(2+name, sBar, length)
		out.right(w-3, sRow, strconv.Itoa(r.project.Stars))

		return out
	}
}

func roleStyle(r *resource) lipgloss.Style {
	if r.done() {
		return sText
	}

	return sRow
}

// roleColumns lists the roles and their status. A narrow panel shows only the
// roles, and the color of the current one tells it apart.
func roleColumns(rows []*resource, w int) (*row, func(*resource) *row) {
	name := longest(rows, labelOf)
	wide := w >= 38

	if wide {
		name = min(name, w-16)
	} else {
		name = min(name, w-2)
	}

	draw := func(st lipgloss.Style, label, status string) *row {
		r := &row{}
		r.put(1, st, cut(label, name))

		if wide {
			r.put(3+name, st, status)
		}

		return r
	}

	return draw(sStrong, "ROLE", "STATUS"), func(r *resource) *row { return draw(roleStyle(r), r.label, status(r)) }
}

// timelineColumns draws each role as a bar from its start to its end.
func timelineColumns(now time.Time) columns {
	const statusAt, chartAt = 31, 43

	return func(rows []*resource, w int) (*row, func(*resource) *row) {
		first := now
		for _, r := range rows {
			if r.start.Before(first) {
				first = r.start
			}
		}

		total := float64(months(first, now))
		length := w - 2 - chartAt // one more than the columns after chartAt
		// at is the column where the month of t begins.
		at := func(t time.Time) int {
			return chartAt + int(math.Round(float64(months(first, t)-1)/total*float64(length)))
		}

		// A year label needs five columns, so a narrow chart skips years.
		step := 1
		for float64(length*12*step)/total < 5 {
			step++
		}

		var years []time.Time

		for y := now.Year(); y > first.Year(); y -= step {
			t := time.Date(y, time.January, 1, 0, 0, 0, 0, time.UTC)
			if at(t)+4 <= w-1 {
				years = append([]time.Time{t}, years...)
			}
		}

		head := &row{}
		head.put(1, sStrong, "ROLE")
		head.put(statusAt, sStrong, "STATUS")

		for _, y := range years {
			head.put(at(y), sStrong, strconv.Itoa(y.Year()))
		}

		return head, func(r *resource) *row {
			st, bar := roleStyle(r), sPast
			end := r.end

			if !r.done() {
				bar, end = sBar, now
			}

			out := &row{}
			out.put(1, st, cut(r.label, statusAt-2))
			out.put(statusAt, st, status(r))

			from, to := at(r.start), at(end.AddDate(0, 1, 0))
			to = max(to, from+1)

			for _, y := range years {
				if at(y) < from {
					out.put(at(y), sFaint, dot)
				}
			}

			out.gauge(from, bar, to-from)

			for _, y := range years {
				if at(y) >= to {
					out.put(at(y), sFaint, dot)
				}
			}

			return out
		}
	}
}

// nameWidth is the width of a column with the names of links.
func nameWidth(rows []*resource) int { return min(longest(rows, nameOf)+2, 14) }

// urlColumns lists names and URLs. A narrow panel shows only the names.
func urlColumns(rows []*resource, w int) (*row, func(*resource) *row) {
	name := nameWidth(rows)
	room := w - 2 - name

	draw := func(first, second lipgloss.Style, label, url string) *row {
		r := &row{}
		r.put(1, first, cut(label, name-1))

		if room >= 16 {
			r.put(1+name, second, cut(url, room))
		}

		return r
	}

	return draw(sStrong, sStrong, "NAME", "URL"), func(r *resource) *row {
		return draw(sRow, sText, r.name, address(r.url))
	}
}
