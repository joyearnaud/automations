package tui

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// boldStyle is the style of a Markdown heading and of a **bold** span.
var boldStyle = lipgloss.NewStyle().Bold(true)

// heading is a Markdown heading: one to six hashes at the start of the
// line, a space, then the title up to the end of the line.
var heading = regexp.MustCompile(`^(#{1,6})\s+(.*\S)?\s*$`)

// inlineMarkdown is a **bold** span, then a `code` span, an *emphasis* and
// an _emphasis_: in that order, so that ** wins over *. The text of a span
// opens and closes with a sign that is neither a space nor its marker, so
// the markers of "a ** b" stay; an _emphasis_ opens and closes at a word,
// never inside snake_case.
var inlineMarkdown = regexp.MustCompile(`\*\*(\S(?:.*?\S)?)\*\*` + // 1: bold
	"|`([^`]+)`" + // 2: code
	`|\*([^*\s](?:[^*]*[^*\s])?)\*` + // 3: emphasis
	`|(^|[^[:word:]])(_([^_\s](?:[^_]*[^_\s])?)_)([^[:word:]]|$)`) // 4 to 7: _emphasis_ between its boundaries

// escapedPipe is a \| inside a cell of a table: a pipe, not a column
// separator.
var escapedPipe = regexp.MustCompile(`\\\|`)

// separatorCell is a cell of the separator row of a table: dashes, with
// optional colons at both ends.
var separatorCell = regexp.MustCompile(`^:?-+:?$`)

// tableStyle pads every cell by one space and sets the header in bold.
var tableStyle = table.StyleFunc(func(row, _ int) lipgloss.Style {
	style := lipgloss.NewStyle().Padding(0, 1)
	if row == table.HeaderRow {
		style = style.Bold(true)
	}
	return style
})

// renderMarkdown formats the light Markdown the agents write their reports
// in as text, line by line: a heading loses its hashes and is bold, **x**
// is a bold x, `x`, *x* and _x_ lose their markers; a table gets aligned
// columns, wrapped within width when it is wider than it (width 0: never
// wrapped); list markers, a marker without its pair and everything else
// stay as written.
func renderMarkdown(text string, width int) string {
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); {
		if end := tableEnd(lines, i); end > i {
			out = append(out, renderTable(lines[i:end], width))
			i = end
			continue
		}
		if title := heading.FindStringSubmatch(lines[i]); title != nil {
			out = append(out, boldStyle.Render(renderInline(title[2])))
		} else {
			out = append(out, renderInline(lines[i]))
		}
		i++
	}
	return strings.Join(out, "\n")
}

// tableRow splits a line of a table into its trimmed cells, the optional
// leading and trailing pipes dropped; ok is false when the line has no
// pipe, so cannot be a row.
func tableRow(line string) ([]string, bool) {
	line = strings.TrimSpace(line)
	if !strings.Contains(line, "|") {
		return nil, false
	}
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	cells := strings.Split(escapedPipe.ReplaceAllString(line, "\x00"), "|")
	for i, cell := range cells {
		cells[i] = strings.ReplaceAll(strings.TrimSpace(cell), "\x00", "|")
	}
	return cells, true
}

// tableEnd returns the index after the Markdown table that starts at line
// i, or i when there is none: a header row, a separator row of as many
// cells made of dashes, then the body rows up to the first line without
// a pipe.
func tableEnd(lines []string, i int) int {
	cells, ok := tableRow(lines[i])
	if !ok || i+1 >= len(lines) {
		return i
	}
	sep, ok := tableRow(lines[i+1])
	if !ok || len(sep) != len(cells) {
		return i
	}
	for _, cell := range sep {
		if !separatorCell.MatchString(cell) {
			return i
		}
	}
	end := i + 2
	for end < len(lines) {
		if _, ok := tableRow(lines[end]); !ok {
			break
		}
		end++
	}
	return end
}

// renderTable renders the lines of a table — header, separator, body —
// as a bordered table, each cell keeping its inline Markdown rendered. The
// columns take the width of their widest cell; a table wider than width,
// when width is not zero, is rendered again with its cells wrapped.
func renderTable(lines []string, width int) string {
	header, _ := tableRow(lines[0])
	newTable := func() *table.Table {
		t := table.New().StyleFunc(tableStyle).BorderStyle(subtleStyle)
		for i, line := range lines {
			cells, _ := tableRow(line)
			if len(cells) > len(header) { // the cells beyond the header's are ignored
				cells = cells[:len(header)]
			}
			for j, cell := range cells {
				cells[j] = renderInline(cell)
			}
			switch {
			case i == 0:
				t.Headers(cells...)
			case i > 1:
				t.Row(cells...)
			}
		}
		return t
	}
	t := newTable()
	if out := t.String(); width <= 0 || lipgloss.Width(out) <= width {
		return out
	}
	return newTable().Width(width).String()
}

// renderInline replaces the Markdown spans of one line, a bold span's text
// being rendered first: **a `b` c** gives a bold "a b c". The sign that
// closes an _emphasis_ is left to the next search, which may need it to
// open the following one: _a_ _b_ gives "a b".
func renderInline(line string) string {
	var b strings.Builder
	pos := 0
	for pos < len(line) {
		m := inlineMarkdown.FindStringSubmatchIndex(line[pos:])
		if m == nil {
			break
		}
		text := func(group int) string { return line[pos+m[2*group] : pos+m[2*group+1]] }
		b.WriteString(line[pos : pos+m[0]])
		switch {
		case m[2] >= 0: // bold
			b.WriteString(boldStyle.Render(renderInline(text(1))))
		case m[4] >= 0: // code
			b.WriteString(text(2))
		case m[6] >= 0: // emphasis
			b.WriteString(text(3))
		default: // _emphasis_, after the sign that opens it; the one closing it follows
			b.WriteString(text(4) + text(6))
		}
		pos += m[1]
		if m[14] >= 0 && m[15] > m[14] {
			pos -= m[15] - m[14] // the search resumes at that sign
		}
	}
	b.WriteString(line[pos:])
	return b.String()
}
