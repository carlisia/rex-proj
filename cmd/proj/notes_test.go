package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/carlisia/rex-proj/internal/project"
)

// told is a workspace with notes: two active projects, one that waits, and an archived one.
func told(t *testing.T) {
	t.Helper()
	w := newWorld(t) // with P-001 x, active and without steps
	root := w.filed("work", "work/P-002 queue", "work/P-003 legal", "work/x_Archived/P-004 links")
	for folder, text := range map[string]string{
		"P-002 queue":            "---\nstatus: active\n---\n## Do Next\n\n1. Ask about the database\n\n## Open Questions\n\n- Who pays?\n",
		"P-003 legal":            "---\nstatus: waiting\n---\n## Do Next\n\n1. Wait\n",
		"x_Archived/P-004 links": "---\nstatus: active\n---\n## Do Next\n\n1. Old step\n",
	} {
		w.write(filepath.Join(root, "work", folder, "README.md"), text)
	}
	w.write(filepath.Join(root, "work", "P-002 queue", "log.md"),
		"#### 2026-12-30\n\n- **Ruled out Redis.** It loses jobs.\n\n  More on that.\n\n#### 2026-12-29\n\n- **Began.** Yes.\n")
	w.write(filepath.Join(root, "work", "x_Archived", "P-004 links", "log.md"), "#### 2026-12-30\n\n- Fixed the links\n")
	t.Chdir(t.TempDir())
}

func TestNotesCommands(t *testing.T) {
	told(t)
	const queue, legal = "work/P-002 queue\n1. Ask about the database\n", "work/P-003 legal\n1. Wait\n"
	for _, test := range []struct {
		command, out, notes string
	}{
		{"next", queue, "note: no next steps in P-001 x\n"},
		{"next work/", queue, ""},
		{"next -c work --status active,waiting", queue + "\n" + legal, ""},
		{"next 3", legal, ""},
		{"next links", "work/P-004 links\n1. Old step\n", ""},
		{"next --archived", "work/P-004 links\n1. Old step\n", ""},
		{"log", "2026-12-30\n\nwork/P-002 queue\n- Ruled out Redis. It loses jobs.\n  More on that.\n\n" +
			"work/P-004 links\n- Fixed the links\n\n2026-12-29\n\nwork/P-002 queue\n- Began. Yes.\n", ""},
		{"log --since 2026-12-30 --archived", "2026-12-30\n\nwork/P-004 links\n- Fixed the links\n", ""},
		{"log --since 2026-12-31", "", "note: nothing is logged since 2026-12-31\n"},
		{"log 1", "", "note: nothing is logged yet; /rex-proj-checkpoint writes the log\n"},
		{"standup --since 2026-12-29 --no-archived", "work/P-002 queue\nDone\n- Began.\n- Ruled out Redis.\n" +
			"\nNext\n1. Ask about the database\n\nOpen questions\n- Who pays?\n", ""},
		{"questions", "work/P-002 queue\n- Who pays?\n", ""},
		{"questions 3", "", "note: no open questions in work/P-003 legal\n"},
		{"questions -c work --status waiting", "", "note: no open questions in work/P-003 legal\n"},
		{"standup --since 2026-12-31", "", "note: nothing is logged since 2026-12-31\n"},
	} {
		args := strings.Fields(test.command)
		cmd := nextCmd()
		switch args[0] {
		case "log":
			cmd = logCmd()
		case "questions":
			cmd = questionsCmd()
		case "standup":
			cmd = standupCmd()
		}
		if out, notes, err := ran(cmd, args[1:]...); err != nil || out != test.out || notes != test.notes {
			t.Errorf("proj %s: %v\n%s\nnotes = %q", test.command, err, out, notes)
		}
	}
	for command, want := range map[string]string{"soon": `"soon" is no day`, "": "is no day", "2026-02-30": "is no day"} {
		if _, _, err := ran(logCmd(), "--since", command); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("--since %q: %v", command, err)
		}
	}
}

func TestDay(t *testing.T) {
	friday := time.Date(2027, 1, 1, 9, 0, 0, 0, time.Local)
	for typed, want := range map[string]string{
		"today": "2027-01-01", "Yesterday": "2026-12-31", "monday": "2026-12-28", "friday": "2026-12-25", "2026-11-03": "2026-11-03",
	} {
		if got, err := day(typed, friday); err != nil || got != want {
			t.Errorf("day(%q) = %q, %v; want %q", typed, got, err, want)
		}
	}
	for after, want := range map[int]string{0: "2026-12-31", 1: "2027-01-01", 2: "2027-01-01", 3: "2027-01-01", 4: "2027-01-04"} {
		if got := workday(friday.AddDate(0, 0, after)); got != want {
			t.Errorf("the workday before %s = %s, want %s", friday.AddDate(0, 0, after).Weekday(), got, want)
		}
	}
}

// The path of a project can end in a slash, as completion writes it, and is then no category. Where only
// archived projects match, that is said.
func TestNextOfAPathAndOfArchivedProjects(t *testing.T) {
	told(t)
	root := os.Getenv("REXPROJ")
	if err := os.MkdirAll(filepath.Join(root, "garden", "x_Archived"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "work", "P-002 queue"), filepath.Join(root, "garden", "x_Archived", "P-001 queue")); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct{ arg, out, notes string }{
		{filepath.Join(root, "work", "P-003 legal") + "/", "work/P-003 legal\n1. Wait\n", ""},
		{filepath.Join(root, "work", "x_Archived", "P-004 links") + "/", "work/P-004 links\n1. Old step\n", ""},
		{"", "garden/P-001 queue\n1. Ask about the database\n\nwork/P-002 queue\n1. Ask about the database\n\nwork/P-003 legal\n1. Wait\n\nwork/P-004 links\n1. Old step\n", "note: no next steps in P-001 x\n"},
		{"garden/", "", "note: only archived projects match; with --archived they are shown\n"},
	} {
		if out, notes, err := ran(nextCmd(), test.arg); err != nil || out != test.out || notes != test.notes {
			t.Errorf("proj next %q: %v\n%s\nnotes = %q", test.arg, err, out, notes)
		}
	}
}

// Logs that are off the disk are asked for side by side: one after the other, each could take the whole
// limit without a network.
func TestLogAsksForAllAtOnce(t *testing.T) {
	w := newWorld(t)
	root := w.filed("work")
	var logs []string
	for _, name := range []string{"P-002 a", "P-003 b", "P-004 c"} {
		logs = append(logs, filepath.Join(root, "work", name, "log.md"))
		w.write(logs[len(logs)-1], "#### 2026-12-31\n\n- Did it\n")
	}
	asked := inCloud(t, false, logs...)
	all := make(chan struct{})
	var once sync.Once
	ask := project.Cloud.Ask
	project.Cloud.Ask = func(ctx context.Context, path string) error {
		err := ask(ctx, path)
		if len(asked()) == len(logs) {
			once.Do(func() { close(all) })
		}
		select {
		case <-all:
		case <-time.After(2 * time.Second):
			t.Errorf("%s was asked for alone", path)
		}
		return err
	}
	if out, notes, err := ran(logCmd()); err != nil || strings.Count(out, "- Did it") != len(logs) || notes != "" {
		t.Errorf("%q, %q, %v", out, notes, err)
	}
}

// What cannot be read has one note for a project, however many of its parts are missing.
func TestStandupSaysOnceWhatItCannotRead(t *testing.T) {
	w := newWorld(t)
	dir := filepath.Join(w.filed("work"), "work", "P-002 a")
	w.write(filepath.Join(dir, "README.md"), "---\ncheckpoint: checkpoint\n---\n")
	w.write(filepath.Join(dir, "log.md"), "#### 2026-12-31\n\n- Did it\n")
	out, notes, err := ran(standupCmd(), "--since", "2026-12-31")
	if err != nil || out != "work/P-002 a\nDone\n- Did it\n" || strings.Count(notes, "no such file") != 1 {
		t.Errorf("%q, %q, %v", out, notes, err)
	}
}

// A day without --since is taken for the name of a project.
func TestADayWithoutSince(t *testing.T) {
	told(t)
	for typed, want := range map[string]string{
		"today": "; for a day, write --since today", "2026-12-30": "; for a day, write --since 2026-12-30", "soon": "",
	} {
		for _, cmd := range []*cobra.Command{logCmd(), standupCmd()} {
			want := fmt.Sprintf("no project matches %q; \"proj list\" lists them%s", typed, want)
			if out, _, err := ran(cmd, typed); err == nil || out != "" || err.Error() != want {
				t.Errorf("proj %s %s: %q, %v; want %q", cmd.Name(), typed, out, err, want)
			}
		}
	}
}
