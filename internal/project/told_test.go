package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestWhatTheNotesSay(t *testing.T) {
	p := Project{Dir: t.TempDir()}
	if days, err := p.Log(""); err != nil || days != nil {
		t.Errorf("without a log: %v, %v", days, err)
	}
	p.Checkpoint = filepath.Join(p.Dir, "checkpoint", "README.md")
	for name, text := range map[string]string{
		"README.md": "# Mine\n\n## Do Next\n\n- not the checkpoint\n",
		"log.md": "# Log\n\nWords of mine.\n\n## 2026\n\n### December\n\n#### 2026-12-30\n\n- **Old.** Done.\n\n#### 2026-12-31 (Thursday)\n\n" +
			"- **Ruled out Redis.** It loses\n  jobs.\n- Plain\n\n## 2027\n\n### January\n\nNo day.\n\n#### 2027-01-01\n\n- **New.**\n",
		"checkpoint/README.md": "# X\n\n## Do next\n\n1. Ask\n   twice\n2. [x] Asked\n\nAll of it is in the other file.\n\n## Open Questions\n\n- Who?\n",
		"checkpoint/03-next-steps.md": "## Remaining Actions\n\n- [ ] Ask\n\n## Open Questions & Blockers\n\n- [ ] Legal\n- [X] Money\n\n" +
			"```\n## Do Next\n- in a fence\n```\n",
	} {
		file := filepath.Join(p.Dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	days, err := p.Log("2026-12-31")
	if err != nil || len(days) != 2 || days[0].Date != "2027-01-01" || days[1].Date != "2026-12-31" ||
		!slices.Equal(days[1].Entries, []string{"- **Ruled out Redis.** It loses\n  jobs.", "- Plain"}) {
		t.Errorf("the log = %q, %v", days, err)
	}
	if steps, err := p.Next(); err != nil || !slices.Equal(steps, []string{"1. Ask\n   twice"}) {
		t.Errorf("next = %q, %v", steps, err)
	}
	if open, err := p.Open(); err != nil || !slices.Equal(open, []string{"- Who?", "- [ ] Legal"}) {
		t.Errorf("open = %q, %v", open, err)
	}
}

func TestHeadline(t *testing.T) {
	for entry, want := range map[string]string{
		"- **Ruled out Redis.** It loses jobs.":    "Ruled out Redis.",
		"- **Redis:** it loses\n  **all** jobs":    "Redis: it loses all jobs",
		"2. Plain, with no sentence in bold":       "Plain, with no sentence in bold",
		"- **never closed":                         "never closed",
		"- **** nothing in it":                     " nothing in it",
		"- **Moved it to `a.b`.** See the\n  file": "Moved it to `a.b`.",
	} {
		if got := Headline(entry); got != want {
			t.Errorf("Headline(%q) = %q, want %q", entry, got, want)
		}
	}
}

// A person writes the notes too, and nothing that is there is left out without a word.
func TestNotesThatAPersonWrote(t *testing.T) {
	const day = "#### 2026-12-31\n\n"
	for name, test := range map[string]struct {
		log, next string
		want      []string
		fails     string
	}{
		"more of a step after an empty line": {next: "1. Ask\n\n   - legal\n\n2. [x] Ship\n\n   By Friday.\n\n3. Rest\n", want: []string{"1. Ask", "   - legal", "3. Rest"}},
		"a tab after the dash":               {next: "-\tAsk\n-\t[x] Ship\n", want: []string{"-\tAsk"}},
		"text that starts with a number":     {next: "#42 breaks\n", want: []string{"#42 breaks"}},
		"code on one line above":             {next: "```go test```\n\n- Ask\n", want: []string{"- Ask"}},
		"a day in parts":                     {log: day + "##### Morning\n\n- A\n\n##### Evening\n\n- B\n", want: []string{"- A", "- B"}},
		"a day in parts under another":       {log: "#### 2026-12-30\n\n" + day + "##### Morning\n\n- A\n", want: []string{"- A"}},
		"a date with a comma":                {log: "#### 2026-12-31, Thursday\n\n- A\n", want: []string{"- A"}},
		"a date after other words":           {log: "#### From 2026-12-31\n\n- A\n", fails: "under no date, 1 of them"},
		"another date in a part of a day":    {log: day + "##### From 2026-12-30\n\n- A\n", want: []string{"- A"}},
		"a date as a link":                   {log: "#### [[2026-12-31]]\n\n- A\n", want: []string{"- A"}},
		"all of it indented":                 {log: day + "  - A\n\n    more\n\n  - B\n", want: []string{"  - A\n    more", "  - B"}},
		"no date":                            {log: day + "- A\n\n### Ideas\n\n- B\n- C\n", want: []string{"- A"}, fails: "under no date, 2 of them"},
	} {
		t.Run(name, func(t *testing.T) {
			p := Project{Dir: t.TempDir()}
			write(t, filepath.Join(p.Dir, logName), test.log)
			write(t, filepath.Join(p.Dir, readmeName), "## Do Next\n\n"+test.next)
			got, err := p.Next()
			if test.log != "" {
				var days []Day
				if days, err = p.Log("2026-12-31"); len(days) == 1 {
					got = days[0].Entries
				}
			}
			if !slices.Equal(got, test.want) || (err != nil) != (test.fails != "") || err != nil && !strings.Contains(err.Error(), test.fails) {
				t.Errorf("%q, %v; want %q", got, err, test.want)
			}
		})
	}
}

// The disk takes the name of a file in either letter case, and so do the commands that write one.
func TestNotesInAnotherLetterCase(t *testing.T) {
	p := Project{Dir: t.TempDir()}
	write(t, filepath.Join(p.Dir, "readme.md"), "## Do Next\n\n- Ask\n")
	write(t, filepath.Join(p.Dir, "Log.md"), "#### 2026-12-31\n\n- A\n")
	steps, errNext := p.Next()
	days, errLog := p.Log("")
	if errNext != nil || errLog != nil || !slices.Equal(steps, []string{"- Ask"}) || len(days) != 1 {
		t.Errorf("%q, %v; %q, %v", steps, errNext, days, errLog)
	}
}

// Without the README.md of a checkpoint, or with a conflict where the project names the checkpoint, its
// steps are not known, which is not the same as none.
func TestStepsThatAreNotKnown(t *testing.T) {
	root := filed(t, "P-001 a", "P-002 b")
	write(t, filepath.Join(root, "P-001 a", "README.md"), "---\ncheckpoint: checkpoint\n---\n")
	write(t, filepath.Join(root, "P-001 a", "checkpoint", "03-next-steps.md"), "## Open Questions\n\n- Who?\n")
	write(t, filepath.Join(root, "P-002 b", "README.md"), "---\n<<<<<<< HEAD\nstatus: done\n=======\nstatus: active\n>>>>>>> b\ncheckpoint: checkpoint\n---\n")
	write(t, filepath.Join(root, "P-002 b", "checkpoint", "README.md"), "## Do Next\n\n- Ask\n")
	found, err := Find(root, nil)
	if err != nil || len(found) != 2 {
		t.Fatal(found, err)
	}
	for i, want := range []string{"there is no README.md in its checkpoint folder", "has a git conflict"} {
		if steps, err := found[i].Next(); steps != nil || err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %q, %v; want %q", found[i].Name, steps, err, want)
		}
	}
	if open, err := found[0].Open(); !slices.Equal(open, []string{"- Who?"}) || err == nil {
		t.Errorf("the open questions that are there: %q, %v", open, err)
	}
}

// The error for a log that stays off the disk names the log.
func TestALogThatDoesNotArrive(t *testing.T) {
	p := Project{Dir: filepath.Join(t.TempDir(), "P-003 a")}
	log := filepath.Join(p.Dir, logName)
	write(t, log, "#### 2026-12-31\n\n- A\n")
	d := newDrive(t, log)
	d.stays, cloudLimit = true, 100*time.Millisecond
	if _, err := p.Log(""); err == nil || !strings.Contains(err.Error(), "its log.md did not arrive in 100ms") {
		t.Error(err)
	}
}
