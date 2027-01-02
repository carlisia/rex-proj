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
		"- [ ] **Me:** ask about `jobs`":                              "- <Me:> ask about jobs",
		"1. [ ] One\n   - [ ] in it\n   - [x] is done":                "1. One\n   - in it\n   - [x] is done",
		"- **Run `make **/x` first.** Then wait":                      "- <Run make **/x first.> Then wait",
		"- **Two\n  lines** and **more**":                             "- <Two\n  lines> and <more>",
		"- `ls **/*.go **` and *.md, 2 ** 3":                          "- ls **/*.go ** and *.md, 2 ** 3",
		"- an open ` or ** stays":                                     "- an open ` or ** stays",
		"- so:\n  ```sh\n  a `b` **c**\n  - [ ] d\n  ```\n  **then**": "- so:\n  ```sh\n  a `b` **c**\n  - [ ] d\n  ```\n  <then>",
		"- Ask [legal](https://example.com) [ ]":                      "- Ask [legal](https://example.com) [ ]",
		"- a\x1b[31m red\u202e one":                                   "- a[31m red one",
	} {
		for _, lit := range []bool{false, true} {
			var out strings.Builder
			p := penFor(&plainText{to: &out, lit: lit})
			p.note(note)
			if err := p.all.Flush(); err != nil {
				t.Fatal(err)
			}
			expect := strings.NewReplacer("<", "", ">", "").Replace(want) + "\n"
			if lit {
				expect = strings.NewReplacer("<", "\x1b[1m", ">", "\x1b[0m").Replace(want) + "\n"
			}
			if out.String() != expect {
				t.Errorf("in a terminal %v: %q\n got %q\nwant %q", lit, note, out.String(), expect)
			}
		}
	}
}

// A terminal gets the text that a pipe gets, with styles around it.
func TestATerminalGetsTheSameText(t *testing.T) {
	told(t)
	styles := regexp.MustCompile("\x1b\\[[0-9;]+m")
	for command, want := range map[string]string{
		"next":                       "\x1b[1;36mwork/P-002 queue\x1b[0m\n1. Ask",
		"log":                        "\x1b[1m2026-12-30\x1b[0m\n\n\x1b[1;36mwork/P-002 queue\x1b[0m\n- \x1b[1mRuled out Redis.\x1b[0m It",
		"standup --since 2026-12-29": "\x1b[2mOpen questions\x1b[0m\n- Who pays?",
		"list":                       "\x1b[1mactive\x1b[0m            \x1b[1mwork/P-002 queue\x1b[0m\nwaiting           work/P-003 legal\n\x1b[2mactive, archived\x1b[0m",
		"categories":                 "\x1b[2mCATEGORY\x1b[0m",
	} {
		args := strings.Fields(command)
		cmds := map[string]func() *cobra.Command{"next": nextCmd, "log": logCmd, "standup": standupCmd, "list": listCmd, "categories": categoriesCmd}
		plain, _, err := ran(cmds[args[0]](), args[1:]...)
		if err != nil {
			t.Fatal(err)
		}
		var out strings.Builder
		cmd := cmds[args[0]]()
		cmd.SetOut(&plainText{to: &out, lit: true})
		cmd.SetArgs(args[1:])
		if err := cmd.Execute(); err != nil {
			t.Fatal(err)
		}
		if got := styles.ReplaceAllString(out.String(), ""); got != plain {
			t.Errorf("proj %s: a terminal gets\n%s\nand a pipe\n%s", command, got, plain)
		}
		if !strings.Contains(out.String(), want) {
			t.Errorf("proj %s: %q is not in\n%q", command, want, out.String())
		}
	}
}
