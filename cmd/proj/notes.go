package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/carlisia/rex-proj/internal/project"
	"github.com/carlisia/rex-proj/internal/text"
)

const sinceHelp = "only from this day on: today, yesterday, a weekday or a date"

func nextCmd() *cobra.Command {
	return stepsCmd(steps{
		name: "next", what: "next steps", is: isOpen, of: project.Project.Next,
		unless: []string{project.Active},
	}, &cobra.Command{
		Short: "Show the next steps of your active projects",
		Long: "Show the next steps of your active projects, or of the ones that match, from\n" +
			"\"Do Next\" in the README.md of the checkpoint. Steps that are checked off\n" +
			"are left out.\n\n" +
			"The projects are the ones that \"proj list\" finds with the same arguments and\n" +
			"options. Unless you name a project or a status, that is every active project\n" +
			"that is not archived.",
		Example: "  proj next\n\n" +
			"  # two categories\n" +
			"  proj next --category work,research\n\n" +
			"  # what you are waiting for too\n" +
			"  proj next --status active,waiting\n\n" +
			"  # one project, whatever its status\n" +
			"  proj next 26",
	})
}

func questionsCmd() *cobra.Command {
	return stepsCmd(steps{
		name: "questions", what: "open questions", is: isAsk, of: project.Project.Open,
		unless: []string{project.Active, project.Waiting}, quiet: true,
	}, &cobra.Command{
		Short: "Show the open questions of your projects",
		Long: "Show the open questions of your active and waiting projects, or of the ones that\n" +
			"match, from \"Open Questions\" in the checkpoint. Questions that are checked off\n" +
			"are left out.\n\n" +
			"The projects are the ones that \"proj list\" finds with the same arguments and\n" +
			"options. Unless you name a project or a status, that is every active or waiting\n" +
			"project that is not archived.",
		Example: "  proj questions\n\n" +
			"  # one category\n" +
			"  proj questions --category work\n\n" +
			"  # one project, whatever its status\n" +
			"  proj questions 26",
	})
}

// steps is what a command shows from one section of each checkpoint.
type steps struct {
	name, what string
	is         sign
	of         func(project.Project) ([]string, error)
	unless     []string // the statuses of the projects, unless the user names a project or a status
	quiet      bool     // whether a project without any is named only if nothing else is shown
}

func stepsCmd(show steps, cmd *cobra.Command) *cobra.Command {
	var only filters
	cmd.Use = show.name + " [CATEGORY/|NUMBER|WORDS|PATH]"
	cmd.ValidArgsFunction = only.complete
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		return telling(cmd, func(out pen, notes io.Writer) error {
			all := len(args) == 0 || aCategory(args)
			if all && len(only.statuses) == 0 && !only.archived {
				only.statuses = show.unless
			}
			found, err := only.projects(notes, args)
			if err != nil {
				return err
			}
			if all && !only.archived && len(found) > 0 {
				if found = slices.DeleteFunc(found, project.Project.Archived); len(found) == 0 {
					fmt.Fprintln(notes, "note: only archived projects match; with --archived they are shown")
				}
			}
			project.AskForCheckpoints(found)
			var without []project.Project
			said := 0
			for _, p := range found {
				has, err := show.of(p)
				if err != nil {
					unread(notes, p, err)
				} else if len(has) == 0 {
					without = append(without, p)
				}
				if len(has) > 0 {
					name(out, &said, p)
					lines(out, show.is, has)
				}
			}
			if len(without) > 0 && (said == 0 || !show.quiet) {
				fmt.Fprintf(notes, "note: no %s in %s\n", show.what, text.Inert(someNames(without)))
			}
			return nil
		})
	}
	only.flags(cmd)
	return cmd
}

func logCmd() *cobra.Command {
	var only filters
	var since string
	cmd := &cobra.Command{
		Use:   "log [CATEGORY/|NUMBER|WORDS|PATH]",
		Short: "Show what got done, by day",
		Long: "Show what got done, by day with the newest first, from the log.md of each\n" +
			"project. It only reads: /rex-proj-checkpoint writes the log, and so does\n" +
			"\"/rex-proj-vantage write-log\".\n\n" +
			"The projects are the ones that \"proj list\" finds with the same arguments and\n" +
			"options, so the archived ones too. --since monday is the last Monday that is\n" +
			"over, and that day is shown too.",
		Example: "  proj log --since yesterday\n\n" +
			"  # one category, this month\n" +
			"  proj log --category work --since 2027-01-01\n\n" +
			"  # all that one project has\n" +
			"  proj log 26",
		ValidArgsFunction: only.complete,
		RunE: func(cmd *cobra.Command, args []string) error {
			from := ""
			if cmd.Flags().Changed("since") {
				var err error
				if from, err = day(since, time.Now()); err != nil {
					return err
				}
			}
			return telling(cmd, func(out pen, notes io.Writer) error {
				found, err := only.projects(notes, args)
				if err != nil || len(found) == 0 {
					return orSince(err, args)
				}
				type done struct {
					project.Project
					entries []string
				}
				days := map[string][]done{}
				project.AskForLogs(found)
				for _, p := range found {
					logged, err := p.Log(from)
					if err != nil {
						unread(notes, p, err)
					}
					for _, d := range logged {
						days[d.Date] = append(days[d.Date], done{p, d.Entries})
					}
				}
				if len(days) == 0 {
					fmt.Fprintln(notes, "note: nothing is logged"+sinceWhen(from))
					return nil
				}
				dates := slices.Sorted(maps.Keys(days))
				slices.Reverse(dates)
				for i, date := range dates {
					if i > 0 || out.screen {
						out.line(normal, "")
					}
					out.day(date)
					said := 0
					for _, d := range days[date] {
						name(out, &said, d.Project)
						lines(out, isDone, d.entries)
					}
				}
				return nil
			})
		},
	}
	only.flags(cmd)
	cmd.Flags().StringVar(&since, "since", "", sinceHelp)
	completeSince(cmd)
	return cmd
}

func standupCmd() *cobra.Command {
	var only filters
	var since string
	cmd := &cobra.Command{
		Use:   "standup [CATEGORY/|NUMBER|WORDS|PATH]",
		Short: "Show what got done, what is next, and what is still open",
		Long: "Show what got done since the last workday, what is next, and what is still open,\n" +
			"for each project that something got done in. On a Monday that is since Friday.\n\n" +
			"Done is the first sentence of each entry in the project's log.md. Next is what\n" +
			"\"proj next\" shows. Open questions are the ones that the checkpoint has.\n\n" +
			"The projects are the ones that \"proj list\" finds with the same arguments and\n" +
			"options, so the archived ones too.",
		Example: "  proj standup\n\n" +
			"  # one category, to paste in its channel\n" +
			"  proj standup --category work | pbcopy\n\n" +
			"  # after a week away\n" +
			"  proj standup --since 2026-12-21",
		ValidArgsFunction: only.complete,
		RunE: func(cmd *cobra.Command, args []string) error {
			from := workday(time.Now())
			if cmd.Flags().Changed("since") {
				var err error
				if from, err = day(since, time.Now()); err != nil {
					return err
				}
			}
			return telling(cmd, func(out pen, notes io.Writer) error {
				found, err := only.projects(notes, args)
				if err != nil || len(found) == 0 {
					return orSince(err, args)
				}
				said := 0
				project.AskForLogs(found)
				for _, p := range found {
					logged, err := p.Log(from)
					if err != nil {
						unread(notes, p, err)
					}
					var did []string
					for _, d := range slices.Backward(logged) { // the oldest first, as one tells it
						for _, entry := range d.Entries {
							did = append(did, "- "+project.Headline(entry))
						}
					}
					if len(did) == 0 {
						continue
					}
					next, errNext := p.Next()
					open, errOpen := p.Open()
					if err := cmp.Or(errNext, errOpen); err != nil {
						unread(notes, p, err)
					}
					name(out, &said, p)
					first := true
					for _, part := range []struct {
						name string
						is   sign
						has  []string
					}{{"Done", isDone, did}, {"Next", isOpen, next}, {"Open questions", isAsk, open}} {
						if len(part.has) > 0 {
							if !first {
								out.line(normal, "")
							}
							first = false
							out.label(part.is, part.name)
							lines(out, part.is, part.has)
						}
					}
				}
				if said == 0 {
					fmt.Fprintln(notes, "note: nothing is logged"+sinceWhen(from))
				}
				return nil
			})
		},
	}
	only.flags(cmd)
	cmd.Flags().StringVar(&since, "since", "", sinceHelp+" (default: the last workday)")
	completeSince(cmd)
	return cmd
}

// name prints a project's name, after an empty line for all but the first thing said.
func name(out pen, said *int, p project.Project) {
	if *said > 0 {
		out.line(normal, "")
	}
	*said++
	out.line(title, text.Shown(p.FullName()))
}

func lines(out pen, is sign, notes []string) {
	for _, one := range notes {
		out.note(is, one)
	}
}

// unread says that a project's notes, or some of them, are not in what is shown.
func unread(notes io.Writer, p project.Project, err error) {
	fmt.Fprintf(notes, "note: notes of %s are missing here: %s\n", text.Inert(p.FullName()), text.Inert(err.Error()))
}

func sinceWhen(from string) string {
	if from == "" {
		return " yet; /rex-proj-checkpoint writes the log"
	}
	return " since " + from
}

func completeSince(cmd *cobra.Command) {
	offers := []string{"today", "yesterday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}
	_ = cmd.RegisterFlagCompletionFunc("since", cobra.FixedCompletions(offers, cobra.ShellCompDirectiveNoFileComp))
}

// day returns the date that the user means, as in "2027-01-01". A weekday is the last one that is over.
func day(typed string, now time.Time) (string, error) {
	word := strings.ToLower(strings.TrimSpace(typed))
	switch word {
	case "today":
		return now.Format(time.DateOnly), nil
	case "yesterday":
		return now.AddDate(0, 0, -1).Format(time.DateOnly), nil
	}
	for ago := 1; ago <= 7; ago++ {
		if then := now.AddDate(0, 0, -ago); word == strings.ToLower(then.Weekday().String()) {
			return then.Format(time.DateOnly), nil
		}
	}
	if _, err := time.Parse(time.DateOnly, word); err != nil {
		return "", fmt.Errorf("%q is no day; write today, yesterday, a weekday such as monday, or a date such as %s", typed, now.Format(time.DateOnly))
	}
	return word, nil
}

// orSince adds to the error for arguments that match no project how to name a day, when they are one.
func orSince(err error, args []string) error {
	typed := strings.Join(args, " ")
	if _, none := day(typed, time.Now()); err == nil || none != nil {
		return err
	}
	return fmt.Errorf("%w; for a day, write --since %s", err, typed)
}

// workday returns the last day before now that is no Saturday and no Sunday.
func workday(now time.Time) string {
	then := now.AddDate(0, 0, -1)
	for then.Weekday() == time.Saturday || then.Weekday() == time.Sunday {
		then = then.AddDate(0, 0, -1)
	}
	return then.Format(time.DateOnly)
}
