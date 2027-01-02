// Command proj is rex-proj, which manages numbered project folders and the Claude Code sessions
// behind them.
package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/carlisia/rex-proj/internal/text"
)

// helpWidth is how many columns the help takes at most, which is what a terminal has at first.
const helpWidth = 80

func main() {
	root := &cobra.Command{
		Use:          "proj",
		Short:        "Manage project folders and the Claude Code sessions behind them",
		Long:         about,
		SilenceUsage: true,
	}
	root.Version = version()
	root.SetOut(screen(os.Stdout))
	root.SetErr(screen(os.Stderr))
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return fmt.Errorf("%w\n\n%s takes:\n%s", err, cmd.CommandPath(), strings.TrimRight(cmd.Flags().FlagUsagesWrapped(helpWidth), "\n"))
	})
	root.SetUsageTemplate(strings.ReplaceAll(root.UsageTemplate(), ".FlagUsages", fmt.Sprintf(".FlagUsagesWrapped %d", helpWidth)))
	for _, part := range []struct {
		id, title string
		commands  []*cobra.Command
	}{
		{"projects", "Projects:", []*cobra.Command{newCmd(), openCmd(), listCmd(), moveCmd(), archiveCmd(), unarchiveCmd(), categoriesCmd()}},
		{"notes", "Your notes:", []*cobra.Command{nextCmd(), logCmd(), standupCmd(), questionsCmd()}},
		{"board", "The board:", []*cobra.Command{boardCmd()}},
		{"agents", "For agents and scripts:", []*cobra.Command{recordCmd(), checkpointCmd(), workerCmd()}},
		{"itself", "rex-proj itself:", []*cobra.Command{skillCmd(), updateCmd(), uninstallCmd()}},
	} {
		root.AddGroup(&cobra.Group{ID: part.id, Title: part.title})
		for _, cmd := range part.commands {
			cmd.GroupID = part.id
			root.AddCommand(cmd)
		}
	}
	root.SetHelpCommandGroupID("itself")
	root.SetCompletionCommandGroupID("itself")
	root.InitDefaultCompletionCmd()
	if bash, _, err := root.Find([]string{"completion", "bash"}); err == nil {
		// The bash of macOS is 3.2, where source reads nothing from <(...) and says nothing.
		bash.Long = strings.Replace(bash.Long, "source <(proj completion bash)", `eval "$(proj completion bash)"`, 1)
		bash.Long = strings.Replace(bash.Long, "your OS's package manager", "your OS's\npackage manager", 1)
	}
	for _, shell := range []string{"bash", "zsh"} {
		if cmd, _, err := root.Find([]string{"completion", shell}); err == nil {
			// Cobra gives a file for Linux first, and rex-proj is for macOS.
			before, rest, _ := strings.Cut(cmd.Long, "#### Linux:\n\n")
			_, after, _ := strings.Cut(rest, "#### macOS:\n\n")
			cmd.Long = before + after
		}
	}
	if zsh, _, err := root.Find([]string{"completion", "zsh"}); err == nil {
		// Every Mac has zsh, and the folder that cobra writes to is there only with Homebrew.
		zsh.Long = strings.Replace(zsh.Long, "proj completion zsh > $(brew --prefix)/share/zsh/site-functions/_proj",
			"echo 'source <(proj completion zsh)' >> ~/.zshrc", 1)
	}
	for _, cmd := range root.Commands() {
		if cmd.HasSubCommands() {
			cmd.Args, cmd.RunE, cmd.DisableFlagsInUseLine = cobra.ArbitraryArgs, group, true
		}
	}
	if root.Execute() != nil {
		os.Exit(1)
	}
}

// plainText writes what a command says without anything that a terminal obeys but the ends of lines and
// tabs. A NUL, which ends a path for another program, is nothing to a terminal. The name of a folder, a README.md and the error of another program can each have such.
type plainText struct {
	to io.Writer
	// What a pen has to know of a terminal: whether to is one, with colors, and how wide.
	screen, lit bool
	width       int

	cut []byte // the start of a character that the next Write has the rest of, as a full buffer leaves it
}

func (p *plainText) Write(said []byte) (int, error) {
	all := append(p.cut, said...)
	whole := len(all)
	for i := max(0, whole-utf8.UTFMax+1); i < whole; i++ {
		if !utf8.FullRune(all[i:]) {
			whole = i
		}
	}
	p.cut = slices.Clone(all[whole:])
	_, err := io.WriteString(p.to, harmless(string(all[:whole])))
	return len(said), err
}

// harmless returns what plainText writes of a text.
func harmless(said string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && r != 0 && text.Obeyed(r) {
			return -1
		}
		return r
	}, said)
}

// group runs a command that does nothing but hold others, such as "proj worker": it shows the
// help, and fails for a name that none of them has, where cobra alone would exit 0.
func group(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return cmd.Help()
	}
	var names []string
	for _, sub := range cmd.Commands() {
		names = append(names, sub.Name())
	}
	return fmt.Errorf("unknown command %q for %q; it has %s", args[0], cmd.CommandPath(), strings.Join(names, ", "))
}

// takes has a command that was given a wrong number of arguments show what it takes.
func takes(right cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if right(cmd, args) != nil {
			return fmt.Errorf("wrong number of arguments: %d; the command is: %s", len(args), cmd.UseLine())
		}
		return nil
	}
}

// about opens the help of proj, above the commands, which cobra lists by itself.
const about = `rex-proj - project folders and Claude Code sessions on a kanban board

Manages numbered project folders and the Claude Code sessions that work on them.
The command is proj.
A project is a plain folder for any type of file. Built for the Rex terminal.

Requirements:
  - macOS
  - Claude Code, to open projects; no other agent can

Optional:
  - Rex, for open sessions, alerts and usage limits
  - Git, to clear "commit ready" on the board once you commit

Environment:
  REXPROJ            Folder that holds your projects (required for the
                     board and for every command on projects)
  PROJ_NOTIFY        Command the board runs when a session needs you
  CLAUDE_CONFIG_DIR  Claude Code's own folder, if it is not ~/.claude

Files:
  $REXPROJ/                         Folders named "P-<number> <title>"
  $REXPROJ/x_Archived/              Archived ones: not on the board, but
                                    "proj unarchive" brings one back
  $REXPROJ/<category>/              Any other folder, for projects of one
                                    kind: with numbers and an x_Archived of
                                    its own. A name that starts with "." or
                                    "_" makes none
  <project>/README.md               The only project file rex-proj writes:
                                    status, rank, session, checkpoint, and
                                    when it was done
  ~/Library/Caches/proj/            What the board remembers, the workers, a
                                    copy of each checkpoint's entries and
                                    the usage limits
  ~/.claude/skills/rex-proj-checkpoint/
  ~/.claude/skills/rex-proj-vantage/
                                    The skills of rex-proj, once "proj skill
                                    setup" has installed them`
