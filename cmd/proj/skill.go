package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/carlisia/rex-proj/internal/integrations/agents/claude"
	"github.com/carlisia/rex-proj/internal/project"
	"github.com/carlisia/rex-proj/skills"
)

const (
	checkpointSkill = "rex-proj-checkpoint"
	vantageSkill    = "rex-proj-vantage"

	// dayGuide is the part of the /rex-proj-vantage skill that is not installed: its SKILL.md has the
	// agent print it.
	dayGuide = vantageSkill + "/day"
)

// skillNames has the skills that are built into rex-proj, in the order in which each command takes them.
var skillNames = []string{checkpointSkill, vantageSkill}

// skillText returns the SKILL.md of a skill that is built into rex-proj, or its part of that name.
func skillText(name string) string {
	switch name {
	case vantageSkill:
		return skills.Vantage
	case dayGuide:
		return skills.VantageDay
	}
	return skills.Proj
}

func skillCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skill",
		Short: "Set up Claude Code to use the skills of rex-proj",
		Long: "Set up Claude Code to use the skills of rex-proj:\n\n" +
			"  rex-proj-checkpoint  writes the checkpoint of a project: notes about where\n" +
			"                       the work stands, for a fresh session to read\n" +
			"  rex-proj-vantage     finds what your projects have already, such as what was\n" +
			"                       tried and what is next, and runs proj for you\n\n" +
			"The skills are built into rex-proj, so they always fit each other. \"proj\n" +
			"update\" updates each installed skill too. After an update of rex-proj by other\n" +
			"means, run \"proj skill setup\" again.\n\n" +
			"All the subcommands are safe to run multiple times.",
	}
	cmd.AddCommand(skillStatusCmd(), skillSetupCmd(), skillUninstallCmd(), skillShowCmd())
	return cmd
}

// oneOf has a command take one of these names, or none.
func oneOf(cmd *cobra.Command, names ...string) {
	cmd.Args = func(cmd *cobra.Command, args []string) error {
		if err := takes(cobra.MaximumNArgs(1))(cmd, args); err != nil {
			return err
		}
		if len(args) == 1 && !slices.Contains(names, args[0]) {
			return fmt.Errorf("unknown skill %q; the names are %s", args[0], strings.Join(names, ", "))
		}
		return nil
	}
	cmd.ValidArgsFunction = func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

// eachSkill does something for the skill that was named, or for each one. A skill that it fails for
// does not stop the next one.
func eachSkill(args []string, do func(name string) error) error {
	if len(args) == 0 {
		args = skillNames
	}
	var failed error
	for _, name := range args {
		failed = errors.Join(failed, do(name))
	}
	return failed
}

func skillShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show [NAME]",
		Short: "Print a skill of rex-proj",
		Long: "Print a skill that this rex-proj has built in, without installing it: the\n" +
			"/rex-proj-checkpoint skill, or the one that you name.\n\n" +
			"rex-proj-vantage/day is a part of the /rex-proj-vantage skill, which the agent\n" +
			"prints when it needs it.",
		Example: "  proj skill show\n\n" +
			"  # the other skill, and its part on the log and the standup\n" +
			"  proj skill show rex-proj-vantage\n" +
			"  proj skill show rex-proj-vantage/day",
		RunE: func(cmd *cobra.Command, args []string) error {
			_, err := fmt.Fprint(cmd.OutOrStdout(), skillText(strings.Join(args, "")))
			return err
		},
	}
	oneOf(cmd, checkpointSkill, vantageSkill, dayGuide)
	return cmd
}

func skillStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Report whether the skills of rex-proj are installed",
		Long: "Report whether the skills of rex-proj are installed in Claude Code, on a line\n" +
			"each. Nothing is changed.\n\n" +
			"A skill is reported as one of:\n\n" +
			"  current      installed and up to date\n" +
			"  outdated     installed by another rex-proj, or edited since\n" +
			"  missing      not installed\n" +
			"  foreign      a file or a link of the same name that rex-proj did not install\n" +
			"  unreadable   the file could not be read\n\n" +
			"The word says it: the exit status is 0 for each of them.",
		Args: takes(cobra.NoArgs),

		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, _ []string) error {
			all, err := findSkills()
			if err != nil {
				return err
			}
			// An update reads the state of each skill from this, by its name.
			for _, s := range all {
				fmt.Fprintf(cmd.OutOrStdout(), "%-11s  %-19s  %s\n", s.state, s.name, s.what)
			}
			return nil
		},
	}
}

func skillSetupCmd() *cobra.Command {
	var dryRun, force bool
	cmd := &cobra.Command{
		Use:   "setup [NAME]",
		Short: "Install the skills of rex-proj into Claude Code",
		Long: "Install the /rex-proj-checkpoint and /rex-proj-vantage skills into Claude Code,\n" +
			"or the one that you name, for all your sessions.\n\n" +
			"Each goes into a folder of its name in the skills folder of the one that\n" +
			"CLAUDE_CONFIG_DIR names, or of ~/.claude when the variable is not set. If you\n" +
			"use more than one config folder, run setup once for each, with the variable\n" +
			"set to that folder. Running setup again is safe, and updates a skill that\n" +
			"another rex-proj installed. If you may have changed that one, its text is kept\n" +
			"beside it.\n\n" +
			"If a skill of that name is there and rex-proj did not install it, it is left\n" +
			"alone and reported as a conflict. Use --force to replace it: its text is kept\n" +
			"beside the new one. A link is never replaced or written through: remove it by\n" +
			"hand first. A conflict with one skill does not stop the other.",
		Example: "  proj skill setup\n\n" +
			"  # one of them alone\n" +
			"  proj skill setup rex-proj-vantage",
		RunE: func(cmd *cobra.Command, args []string) error {
			return eachSkill(args, func(name string) error { return setupSkill(cmd.OutOrStdout(), name, dryRun, force) })
		},
	}
	oneOf(cmd, skillNames...)
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without changing anything")
	cmd.Flags().BoolVar(&force, "force", false, "replace a skill of that name that rex-proj did not install")
	return cmd
}

// setupSkill installs a skill or updates it, and says which.
func setupSkill(out io.Writer, name string, dryRun, force bool) error {
	s, err := findSkill(name)
	if err != nil {
		return err
	}
	did, would := "installed", "would install"
	switch s.state {
	case skillCurrent:
		fmt.Fprintln(out, "already up to date:", s.dir)
		return nil
	case skillOutdated:
		did, would = "updated", "would update"
	case skillForeign:
		if s.fixed {
			return fmt.Errorf("conflict: %s; rex-proj neither replaces it nor writes through it: remove it by hand first", s.what)
		}
		if !force {
			return fmt.Errorf("conflict: rex-proj did not install the skill in %s; to replace it: proj skill setup %s --force", s.dir, s.name)
		}
		did, would = "replaced", "would replace"
	case skillUnreadable:
		return errors.New(s.what)
	}
	if dryRun {
		fmt.Fprintln(out, would+":", s.dir)
		return nil
	}
	switch s.state {
	case skillOutdated:
		if err := s.keepChanges(out); err != nil {
			return err
		}
	case skillForeign:
		// Whoever wrote it may have no other copy.
		kept, err := s.keep()
		if err != nil {
			return err
		}
		fmt.Fprintln(out, "the skill that was there is kept in", kept)
	}
	if err := s.write(); err != nil {
		return err
	}
	fmt.Fprintln(out, did+":", s.dir)
	return nil
}

func skillUninstallCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "uninstall [NAME]",
		Short: "Uninstall the skills of rex-proj from Claude Code",
		Long: "Uninstall the /rex-proj-checkpoint and /rex-proj-vantage skills from Claude\n" +
			"Code, or the one that you name.\n\n" +
			"Only a skill that rex-proj installed goes, and its folder when nothing else is\n" +
			"in it. It goes with any changes that you made to it. A file or a link that\n" +
			"rex-proj did not install is left as it was.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return eachSkill(args, func(name string) error { return uninstallSkill(cmd.OutOrStdout(), name, dryRun) })
		},
	}
	oneOf(cmd, skillNames...)
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without changing anything")
	return cmd
}

// uninstallSkill takes a skill away if rex-proj installed it, and says what became of it.
func uninstallSkill(out io.Writer, name string, dryRun bool) error {
	s, err := findSkill(name)
	if err != nil {
		return err
	}
	switch s.state {
	case skillMissing:
		if !dryRun {
			_ = s.removeFolder() // what a run that was stopped left
		}
		fmt.Fprintln(out, "not installed:", s.dir)
		return nil
	case skillForeign:
		fmt.Fprintln(out, "left alone, since rex-proj did not install it:", s.what)
		return nil
	case skillUnreadable:
		return errors.New(s.what)
	}
	if dryRun {
		fmt.Fprintln(out, "would uninstall:", s.dir)
		return nil
	}
	old, err := s.take()
	if err != nil {
		return err
	}
	if err := os.Remove(old); err != nil {
		return err
	}
	// A folder with other files in it says that it exists, and stays.
	if err := s.removeFolder(); errors.Is(err, fs.ErrExist) {
		fmt.Fprintln(out, "uninstalled:", s.file(), "(its folder has other files, and stays)")
		return nil
	} else if err != nil {
		return err
	}
	fmt.Fprintln(out, "uninstalled:", s.dir)
	return nil
}

// The states of an installed skill, in the words of "rex skill status".
const (
	skillCurrent    = "current"
	skillOutdated   = "outdated"
	skillMissing    = "missing"
	skillForeign    = "foreign"
	skillUnreadable = "unreadable"
)

// skillMark begins the line that an installed copy has under its frontmatter. By this line, in
// any version of the skill, rex-proj knows a copy as one that it installed.
const skillMark = `<!-- Installed by "proj skill setup"`

// skillCopy returns the text that setup installs: the skill of that name with the line of skillMark,
// which ends with the checksum of all the rest.
func skillCopy(name string) string {
	front, guide, _ := strings.Cut(skillText(name), "\n---\n")
	top := front + "\n---\n" + skillMark + `, which replaces this text. Uninstall it with "proj skill uninstall ` + name + `". Checksum:`
	return top + " " + skillSum(top, guide) + markEnd + guide
}

const markEnd = " -->\n"

func skillSum(top, guide string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(top+guide)))[:16]
}

// untouched reports whether a skill is as some rex-proj installed it, of any version.
func untouched(text string) bool {
	top, guide, _ := strings.Cut(text, markEnd)
	at := strings.LastIndex(top, " ")
	return at >= 0 && top[at+1:] == skillSum(top[:at], guide)
}

// installedSkill is what Claude Code has in the place of a skill that is built into rex-proj.
type installedSkill struct {
	name  string // of the skill and of its folder
	own   string // what setup installs
	dir   string // the folder of the skill, there or not
	state string
	what  string // the folder, or what is wrong with it
	text  string // what the file has, when it could be read
	fixed bool   // foreign, and not a plain file that --force may replace
}

func (s installedSkill) file() string { return filepath.Join(s.dir, "SKILL.md") }

// findSkills returns what is in the place of each skill, in the order of skillNames.
func findSkills() (all []installedSkill, err error) {
	for _, name := range skillNames {
		s, err := findSkill(name)
		if err != nil {
			return nil, err
		}
		all = append(all, s)
	}
	return all, nil
}

// findSkill looks at the place of a skill. It follows no link at the folder or at the file.
func findSkill(name string) (installedSkill, error) {
	config, err := claude.ConfigDir()
	if err != nil {
		return installedSkill{}, err
	}
	s := installedSkill{name: name, own: skillCopy(name), dir: filepath.Join(config, "skills", name)}
	s.what = s.dir
	for _, path := range []string{s.dir, s.file()} {
		info, err := os.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			s.state = skillMissing
			return s, nil
		case err != nil:
			s.state, s.what = skillUnreadable, err.Error()
			return s, nil
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				target = err.Error()
			}
			s.state, s.what, s.fixed = skillForeign, path+" is a link to "+target, true
			return s, nil
		case path == s.dir && !info.IsDir():
			s.state, s.what, s.fixed = skillForeign, path+" is not a folder", true
			return s, nil
		case path != s.dir && !info.Mode().IsRegular():
			s.state, s.what, s.fixed = skillForeign, path+" is not a file", true
			return s, nil
		}
	}
	text, err := os.ReadFile(s.file())
	s.text = string(text)
	switch {
	case err != nil:
		s.state, s.what = skillUnreadable, err.Error()
	case s.text == s.own:
		s.state = skillCurrent
	case strings.Contains(s.text, "\n"+skillMark):
		s.state = skillOutdated
	default:
		s.state = skillForeign
	}
	return s, nil
}

// asideName begins the names of the files that setup and uninstall have in the folder of the skill
// while they run. One that is stopped can leave such a file behind.
const asideName = ".setup-"

// beforeSkillMove runs when a file is about to be moved from or to the place of the skill, for a
// test to put another one there at that moment.
var beforeSkillMove = func() {}

// flush is project.Flush, for a test to watch it or to make it fail.
var flush = project.Flush

// write puts the skill in its place, whole or not at all. A file that someone else puts there in
// the meantime stays, and write fails. The old copy goes first, so an update that is stopped right
// then leaves no skill, and the next setup installs it.
func (s installedSkill) write() error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, asideName+"*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(s.own)
	if err := errors.Join(err, tmp.Chmod(0o644), flush(tmp), tmp.Close()); err != nil {
		return err
	}
	old := ""
	if s.state != skillMissing {
		if old, err = s.take(); err != nil {
			return err
		}
	}
	beforeSkillMove()
	// A hard link, unlike a rename, never goes over a file that is there.
	if err = os.Link(tmp.Name(), s.file()); err != nil {
		if _, gone := os.Lstat(s.file()); !errors.Is(gone, fs.ErrNotExist) {
			err = s.changed()
		} else if err = os.Rename(tmp.Name(), s.file()); err != nil && old != "" {
			// A disk without hard links takes the rename. Here neither works, and the old one goes back.
			return errors.Join(err, os.Rename(old, s.file()))
		}
	}
	if old != "" {
		os.Remove(old)
	}
	return err
}

// take moves the file of the skill to another name in its folder, and returns that path. A file
// that is no longer the one findSkill read goes back, and take fails.
func (s installedSkill) take() (string, error) {
	old := filepath.Join(s.dir, fmt.Sprintf("%sold-%d", asideName, os.Getpid()))
	beforeSkillMove()
	if err := os.Rename(s.file(), old); errors.Is(err, fs.ErrNotExist) {
		return "", s.changed()
	} else if err != nil {
		return "", err
	}
	info, err := os.Lstat(old)
	if err == nil && info.Mode().IsRegular() {
		var text []byte
		if text, err = os.ReadFile(old); err == nil && string(text) == s.text {
			return old, nil
		}
	}
	if err == nil {
		err = s.changed()
	}
	return "", errors.Join(err, os.Rename(old, s.file()))
}

func (s installedSkill) changed() error {
	return fmt.Errorf("%s changed in the meantime and is left as it is; run the command again", s.file())
}

// removeFolder removes the folder of the skill if nothing is in it but what a setup or an uninstall
// that was stopped left there. Such a file is empty or a copy that rex-proj installed.
func (s installedSkill) removeFolder() error {
	entries, _ := os.ReadDir(s.dir)
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), asideName) || !e.Type().IsRegular() {
			continue
		}
		path := filepath.Join(s.dir, e.Name())
		if text, err := os.ReadFile(path); err == nil && (len(text) == 0 || strings.Contains(string(text), "\n"+skillMark)) {
			os.Remove(path)
		}
	}
	return os.Remove(s.dir)
}
