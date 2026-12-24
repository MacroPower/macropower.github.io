// Package markdown renders the markdown of a post to styled terminal lines.
//
// [Render] wraps text at spaces and hyphens, indents the lines that continue a
// list item or a quote, and records the line of each heading. A line of a
// diagram can be wider than the text. [Outline] finds the headings without
// rendering.
package markdown
