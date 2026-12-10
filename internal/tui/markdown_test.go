package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The light Markdown of the reports renders as text: a heading loses its
// hashes and is bold, **x** is a bold x, `x`, *x* and _x_ lose their
// markers; list markers and a marker without its pair stay as written.
func TestRenderMarkdown_inline(t *testing.T) {
	cases := map[string]string{
		"🟢 **Sauvegarde — aujourd'hui, 9 h**": "🟢 Sauvegarde — aujourd'hui, 9 h",
		"- **Dossiers** : 18/18":              "- Dossiers : 18/18",
		"`fileCount = 0`":                     "fileCount = 0",
		"**a `b` c**":                         "a b c",
		"_italique_ et *stil*":                "italique et stil",
		"_a_ _b_":                             "a b", // the space closing one opens the next
		"## Titre":                            "Titre",
		"- item":                              "- item",
		"1. premier":                          "1. premier",
		"a ** b":                              "a ** b", // unmatched markers stay
	}
	for in, want := range cases {
		if got := Strip(renderMarkdown(in, 0)); got != want {
			t.Errorf("renderMarkdown(%q) = %q, want %q", in, got, want)
		}
	}
}

// A Markdown table renders as a table: the separator row goes, the columns
// are aligned and padded, the header is bold, a cell keeps its inline
// Markdown rendered, \| is a pipe inside a cell and a short row is
// completed. The table ends at the blank line and the rest renders as
// written.
func TestRenderMarkdown_table(t *testing.T) {
	in := "| Colonne | **Image** |\n" +
		"| :--- | ---: |\n" +
		"| `a` | b \\| c |\n" +
		"| court |\n" +
		"\n" +
		"- après le tableau"
	want := strings.Join([]string{
		"╭─────────┬───────╮",
		"│ Colonne │ Image │",
		"├─────────┼───────┤",
		"│ a       │ b | c │",
		"│ court   │       │",
		"╰─────────┴───────╯",
		"",
		"- après le tableau",
	}, "\n")
	if got := Strip(renderMarkdown(in, 0)); got != want {
		t.Errorf("renderMarkdown(table) =\n%s\nwant\n%s", got, want)
	}
}

// A header row without its separator row, or followed by a separator of
// another shape, is not a table: the lines stay as written.
func TestRenderMarkdown_notATable(t *testing.T) {
	in := "| a | b |\n| texte |\n|---|---|"
	if got, want := Strip(renderMarkdown(in, 0)), in; got != want {
		t.Errorf("renderMarkdown(%q) = %q, want %q", in, got, want)
	}
}

// A table wider than the width wraps inside its cells, not its lines:
// every line fits the width and the column border stays at the same
// column on every row. A table that fits keeps the width of its columns.
func TestRenderMarkdown_tableWidth(t *testing.T) {
	long := "https://example.invalid/" + strings.Repeat("a", 60)
	out := Strip(renderMarkdown("| Nom | Adresse |\n|---|---|\n| maison | "+long+" |", 40))
	border := -1
	for i, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 40 {
			t.Errorf("line %d is %d columns at width 40", i, w)
		}
		if strings.HasPrefix(line, "│") {
			if p := strings.Index(line[1:], "│") + 1; border == -1 {
				border = p
			} else if p != border {
				t.Errorf("line %d: column border at %d, want %d", i, p, border)
			}
		}
	}
	if border == -1 {
		t.Errorf("no table rendered:\n%s", out)
	}
	if w := lipgloss.Width(renderMarkdown("| a | b |\n|---|---|\n| c | d |", 80)); w >= 80 {
		t.Errorf("a table that fits is %d columns wide at width 80", w)
	}
}

// **x** is bold: styled on a terminal with styles, plain x on one without.
func TestRenderMarkdown_boldIsStyled(t *testing.T) {
	if got := renderMarkdown("**gras**", 0); got == "**gras**" || !strings.Contains(got, "\x1b[") && lipgloss.ColorProfile() != termenv.Ascii {
		t.Errorf("bold not styled: %q", got)
	}
}

// A rendered report still wraps at the width it is given: a long address is
// cut between its letters rather than left past the margin.
func TestRenderMarkdown_keepsWrapping(t *testing.T) {
	long := "https://example.invalid/" + strings.Repeat("a", 200)
	out := lipgloss.NewStyle().Width(40).Render(renderMarkdown("voir "+long, 0))
	for _, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w > 40 {
			t.Errorf("line is %d columns at width 40", w)
		}
	}
}
