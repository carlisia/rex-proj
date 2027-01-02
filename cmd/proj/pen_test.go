package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// A note loses the marks of Markdown and nothing else, and a terminal gets its bold text as bold.
func TestNote(t *testing.T) {
	for note, want := range map[string]string{
		"- [ ] **Me:** ask about `jobs`":                              "- <Me:> ask about {jobs}",
		"1. [ ] One\n   - [ ] in it\n   - [x] is done":                "1. One\n   - in it\n   - [x] is done",
		"- **Run `make **/x` first.** Then wait":                      "- <Run make **/x first.> Then wait",
		"- **Two\n  lines** and **more**":                             "- <Two\n  lines> and <more>",
		"- `ls **/*.go **` and *.md, 2 ** 3":                          "- {ls **/*.go **} and *.md, 2 ** 3",
		"- an open ` or ** stays":                                     "- an open ` or ** stays",
		"- so:\n  ```sh\n  a `b` **c**\n  - [ ] d\n  ```\n  **then**": "- so:\n  ```sh\n  a `b` **c**\n  - [ ] d\n  ```\n  <then>",
		"- Ask [legal](https://example.com) [ ]":                      "- Ask [legal](https://example.com) [ ]",
		"- a\x1b[31m red\u202e one":                                   "- a[31m red one",
	} {
		for _, lit := range []bool{false, true} {
			var out strings.Builder
			p := penFor(&plainText{to: &out, lit: lit})
			p.note(isOpen, note)
			if err := p.all.Flush(); err != nil {
				t.Fatal(err)
			}
			expect := strings.NewReplacer("<", "", ">", "", "{", "", "}", "").Replace(want) + "\n"
			if lit {
				expect = strings.NewReplacer("<", "\x1b[1m", "{", "\x1b[36m", ">", "\x1b[0m", "}", "\x1b[0m").Replace(want) + "\n"
			}
			if out.String() != expect {
				t.Errorf("in a terminal %v: %q\n got %q\nwant %q", lit, note, out.String(), expect)
			}
		}
	}
}

// On a terminal, each note has the sign of its part, and goes on under its first word.
func TestNotesOnATerminal(t *testing.T) {
	for _, test := range []struct{ note, want string }{
		{"- [ ] **Me:** ask `jobs`", "  ☐ Me: ask jobs"},
		{"12. Ask the database team about it\n    - [ ] by mail\n    - [x] in the daily\n    or so",
			"  ☐ Ask the database\n    team about it\n    ☐ by mail\n    ✓ in the daily\n    or so"},
		{"- Long\n  - a second level that goes on", "  ☐ Long\n    - a second level\n      that goes on"},
		{"- Run\n  ```\n  make a target with a long name\n  ```", "  ☐ Run\n    ```\n    make a target with a long name\n    ```"},
		{"No item, a paragraph that goes on", "  No item, a paragraph\n  that goes on"},
		{"- Read [`a.md`](b/a.md) and **[c](https://c.io)** [x]", "  ☐ Read a.md and c\n    (https://c.io) [x]"},
		{"- Look at the page of rex-proj", "  ☐ Look at the page of\n    rex-proj"},
		{"  More of the one before", "    More of the one\n    before"},
	} {
		var out strings.Builder
		p := penFor(&plainText{to: &out, screen: true, width: 24})
		p.note(isOpen, test.note)
		if err := p.all.Flush(); err != nil || out.String() != test.want+"\n" {
			t.Errorf("%q\n got %q\nwant %q", test.note, out.String(), test.want)
		}
	}
}

func TestCommandsOnATerminal(t *testing.T) {
	told(t)
	color := strings.NewReplacer("<1>", "\x1b[1m", "<2>", "\x1b[2m", "<g>", "\x1b[32m", "<y>", "\x1b[33m", "<m>", "\x1b[35m",
		"<G>", "\x1b[1;32m", "<Y>", "\x1b[1;33m", "<M>", "\x1b[1;35m", "<t>", "\x1b[1;36m", "</>", "\x1b[0m")
	styles := regexp.MustCompile("<[^>]+>")
	for _, test := range []struct {
		cmd  func() *cobra.Command
		args string
		want string
	}{
		{nextCmd, "work/", "<t>work/P-002 queue</>\n  <m>☐</> Ask about the database\n"},
		{logCmd, "2 --since 2026-12-30", "<Y>2026-12-30 Wednesday </><y>───────────────────────────────────────────────────────────</>\n\n<t>work/P-002 queue</>\n  <g>✓</> <1>Ruled out Redis.</> It loses jobs.\n    More on that.\n"},
		{standupCmd, "2 --since 2026-12-29", "<t>work/P-002 queue</>\n  <G>Done</>\n  <g>✓</> Began.\n  <g>✓</> Ruled out Redis.\n\n" +
			"  <M>Next</>\n  <m>☐</> Ask about the database\n\n  <Y>Open questions</>\n  <y>?</> Who pays?\n"},
		{listCmd, "work/", "<2>STATUS</>            <2>PROJECT</>\n<1>active</>            <1>work/P-002 queue</>\nwaiting           work/P-003 legal\n" +
			"<2>active, archived</>  <2>work/P-004 links</>\n"},
	} {
		for _, lit := range []bool{true, false} {
			want := color.Replace(test.want)
			if !lit {
				want = styles.ReplaceAllString(test.want, "")
			}
			var out strings.Builder
			cmd := test.cmd()
			cmd.SetOut(&plainText{to: &out, screen: true, lit: lit, width: 80})
			cmd.SetArgs(strings.Fields(test.args))
			if err := cmd.Execute(); err != nil || out.String() != want {
				t.Errorf("%s %s: %v\n got %q\nwant %q", cmd.Name(), test.args, err, out.String(), want)
			}
		}
	}
}

// What a command says beside its answer comes after it, and only a terminal gets a line between them.
func TestTheNotesComeLast(t *testing.T) {
	told(t)
	for _, test := range []struct {
		screen bool
		want   string
	}{
		{true, "work/P-002 queue\n  ☐ Ask about the\n    database\n\nnote: no next steps in\n      P-001 x\n"},
		{false, "work/P-002 queue\n1. Ask about the database\nnote: no next steps in P-001 x\n"},
	} {
		var all strings.Builder
		cmd := nextCmd()
		cmd.SetOut(&plainText{to: &all, screen: test.screen, width: 24})
		cmd.SetErr(&plainText{to: &all, screen: test.screen, width: 24})
		cmd.SetArgs(nil)
		if err := cmd.Execute(); err != nil || all.String() != test.want {
			t.Errorf("on a terminal %v: %v\n got %q\nwant %q", test.screen, err, all.String(), test.want)
		}
	}
}
