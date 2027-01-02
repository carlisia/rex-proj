package main

import (
	"bufio"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

// style is how a terminal shows some text: the numbers of an escape sequence, in the terminal's own
// colors, so it follows its theme.
type style string

const (
	normal  style = ""
	bold    style = "1"
	faint   style = "2"
	green   style = "32"
	yellow  style = "33"
	magenta style = "35"
	cyan    style = "36"
	title   style = "1;36" // the name of a project: bold, in cyan, which reads on a dark and a light ground
)

// sign is what a terminal has before a note, in place of the mark of its list item. The name of its part
// has the same color.
type sign struct {
	as   style
	text string
}

var (
	isDone = sign{green, "✓"}
	isOpen = sign{magenta, "☐"}
	isAsk  = sign{yellow, "?"}
)

// pen writes what a command shows. A program gets plain text. A terminal gets the notes set in, with
// signs, and styles if it is to have colors.
type pen struct {
	all         *bufio.Writer
	screen, lit bool
	width       int // in columns, or 0 when it is not known
}

func penFor(to io.Writer) pen {
	if out, is := to.(*plainText); is {
		return pen{bufio.NewWriter(out.to), out.screen, out.lit, out.width}
	}
	return pen{all: bufio.NewWriter(to)}
}

// screen is the standard output for commands, with what it is if it is a terminal. https://no-color.org
func screen(out *os.File) *plainText {
	to := &plainText{to: out}
	if fd := int(out.Fd()); term.IsTerminal(fd) && os.Getenv("TERM") != "dumb" {
		to.screen, to.lit = true, os.Getenv("NO_COLOR") == ""
		to.width, _, _ = term.GetSize(fd)
	}
	return to
}

// styled returns text in a style, which the text itself cannot change.
func (p pen) styled(as style, text string) string {
	text = harmless(text)
	if !p.lit || as == normal || text == "" {
		return text
	}
	return "\x1b[" + string(as) + "m" + text + "\x1b[0m"
}

// line writes a line. Flush returns the first error.
func (p pen) line(as style, text string) { _, _ = p.all.WriteString(p.styled(as, text) + "\n") }

// label writes the name of a part of a project's notes, after an empty line.
func (p pen) label(is sign, text string) {
	before := "\n"
	if p.screen {
		before = "\n  "
	}
	_, _ = p.all.WriteString(before)
	p.line("1;"+is.as, text)
}

var (
	code = regexp.MustCompile("`([^`]+)`")
	item = regexp.MustCompile(`^((?:[-*+]|\d+[.)])[ \t]+)(?:\[ \][ \t]+)?`)
	hung = regexp.MustCompile(`^[ \t]*(?:(?:[-*+]|(?:\x1b\[\d+m)?[☐✓](?:\x1b\[0m)?|\d+[.)])[ \t]+)?`)

	// marks are what unmarked leaves out of Markdown. A block of code is among them so that it stays whole.
	marks = regexp.MustCompile("(?m)^[ \t]*```[^`\n]*\n(?s:.*?)(?:^[ \t]*```[ \t]*$|\\z)" +
		"|" + code.String() +
		"|\\*\\*((?:`[^`]+`|[^\\s`])(?:(?:`[^`]+`|[^`])*?(?:`[^`]+`|[^\\s`]))?)\\*\\*" +
		"|^([ \t]*)((?:[-*+]|\\d+[.)])[ \t]+)\\[([ xX])\\][ \t]+")
)

// unmarked returns a piece of the user's notes without the marks of Markdown: the stars of bold text, the
// backticks around code, and the box of an open step. A box that is checked off still says so.
func (p pen) unmarked(note string) string {
	var out strings.Builder
	at := 0
	for _, m := range marks.FindAllStringSubmatchIndex(note, -1) {
		out.WriteString(p.styled(normal, note[at:m[0]]))
		switch at = m[1]; {
		case m[2] >= 0:
			out.WriteString(p.styled(cyan, note[m[2]:m[3]]))
		case m[4] >= 0:
			out.WriteString(p.styled(bold, code.ReplaceAllString(note[m[4]:m[5]], "$1")))
		case m[6] < 0:
			out.WriteString(p.styled(normal, note[m[0]:m[1]]))
		case p.screen && note[m[10]] == ' ':
			out.WriteString(note[m[6]:m[7]] + p.styled(isOpen.as, isOpen.text) + " ")
		case p.screen:
			out.WriteString(note[m[6]:m[7]] + p.styled(isDone.as, isDone.text) + " ")
		case note[m[10]] == ' ':
			out.WriteString(note[m[6]:m[9]])
		default:
			out.WriteString(note[m[0]:m[1]])
		}
	}
	out.WriteString(p.styled(normal, note[at:]))
	return out.String()
}

// note writes a piece of the user's notes. On a terminal a list item has the sign in place of its mark,
// and what does not fit on a line goes on under its first word. Lines of code stay whole.
func (p pen) note(is sign, note string) {
	if !p.screen {
		_, _ = p.all.WriteString(p.unmarked(note) + "\n")
		return
	}
	in, first, deep := "  ", "  ", 0
	if m := item.FindStringSubmatch(note); m != nil {
		note, deep = note[len(m[0]):], len(m[1])
		in, first = "    ", "  "+p.styled(is.as, is.text)+" "
	}
	fenced := false
	for i, line := range strings.Split(p.unmarked(note), "\n") {
		before := first
		if i > 0 {
			before = in
			space := len(line) - len(strings.TrimLeft(line, " "))
			line = line[min(deep, space):]
		}
		fence := strings.HasPrefix(strings.TrimSpace(line), "```")
		if fence {
			fenced = !fenced
		}
		if p.width > 0 && !fence && !fenced {
			mark := hung.FindString(line)
			under := strings.Repeat(" ", ansi.StringWidth(mark))
			room := max(10, p.width-len(in)-len(under))
			line = mark + strings.ReplaceAll(ansi.Wordwrap(line[len(mark):], room, ""), "\n", "\n"+in+under)
		}
		_, _ = p.all.WriteString(before + line + "\n")
	}
}

// columns prints rows as a table, with two spaces between two columns. A column is as wide as its
// widest cell is on the screen, where a Chinese character takes two places and an accent that
// follows its letter takes none. The first row has the headings, and styles, unless it
// is nil, has the style of each row.
func columns(to io.Writer, rows [][]string, styles []style) error {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], ansi.StringWidth(cell))
		}
	}
	out := penFor(to)
	for r, row := range rows {
		as := normal
		if r == 0 {
			as = faint
		} else if styles != nil {
			as = styles[r]
		}
		for i, cell := range row {
			_, _ = out.all.WriteString(out.styled(as, cell))
			if i < len(row)-1 {
				_, _ = out.all.WriteString(strings.Repeat(" ", widths[i]-ansi.StringWidth(cell)+2))
			}
		}
		out.line(normal, "")
	}
	return out.all.Flush()
}
