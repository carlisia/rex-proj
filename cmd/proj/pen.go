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
	normal style = ""
	bold   style = "1"
	faint  style = "2"
	title  style = "1;36" // the name of a project: bold, in cyan, which reads on a dark and a light ground
)

// pen writes what a command shows. The text is the same everywhere, and only a terminal gets the styles.
type pen struct {
	all   *bufio.Writer
	words *plainText // writes to all
	lit   bool
}

func penFor(to io.Writer) pen {
	p := pen{all: bufio.NewWriter(to)}
	if out, is := to.(*plainText); is {
		p.all, p.lit = bufio.NewWriter(out.to), out.lit
	}
	p.words = &plainText{to: p.all}
	return p
}

// write writes text in a style, which the text itself cannot change. Flush returns the first error.
func (p pen) write(as style, text string) {
	if !p.lit || as == normal || text == "" {
		_, _ = io.WriteString(p.words, text)
		return
	}
	_, _ = p.all.WriteString("\x1b[" + string(as) + "m")
	_, _ = io.WriteString(p.words, text)
	_, _ = p.all.WriteString("\x1b[0m")
}

func (p pen) line(as style, text string) {
	p.write(as, text)
	p.write(normal, "\n")
}

var (
	code = regexp.MustCompile("`([^`]+)`")

	// marks are what note leaves out of Markdown. A block of code is among them so that it stays whole.
	marks = regexp.MustCompile("(?m)^[ \t]*```[^`\n]*\n(?s:.*?)(?:^[ \t]*```[ \t]*$|\\z)" +
		"|" + code.String() +
		"|\\*\\*((?:`[^`]+`|[^\\s`])(?:(?:`[^`]+`|[^`])*?(?:`[^`]+`|[^\\s`]))?)\\*\\*" +
		"|^([ \t]*(?:[-*+]|\\d+[.)])[ \t]+)\\[ \\][ \t]+")
)

// note writes a piece of the user's notes without the marks of Markdown: the stars of bold text, the
// backticks around code, and the box of an open step. A box that is checked off stays, since it says so.
func (p pen) note(text string) {
	at := 0
	for _, m := range marks.FindAllStringSubmatchIndex(text, -1) {
		p.write(normal, text[at:m[0]])
		switch at = m[1]; {
		case m[2] >= 0:
			p.write(normal, text[m[2]:m[3]])
		case m[4] >= 0:
			p.write(bold, code.ReplaceAllString(text[m[4]:m[5]], "$1"))
		case m[6] >= 0:
			p.write(normal, text[m[6]:m[7]])
		default:
			p.write(normal, text[m[0]:m[1]])
		}
	}
	p.line(normal, text[at:])
}

// inColor reports whether a file is a terminal that is to have colors. https://no-color.org
func inColor(to *os.File) bool {
	return term.IsTerminal(int(to.Fd())) && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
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
			out.write(as, cell)
			if i < len(row)-1 {
				out.write(normal, strings.Repeat(" ", widths[i]-ansi.StringWidth(cell)+2))
			}
		}
		out.write(normal, "\n")
	}
	return out.all.Flush()
}
