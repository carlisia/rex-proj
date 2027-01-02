package main

import (
	"bufio"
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
	var only filters
	cmd := &cobra.Command{
		Use:   "next [CATEGORY/|NUMBER|WORDS|PATH]",
		Short: "Show the next steps of your active projects",
		Long: "Show the next steps of your active projects, or of the ones that match, as they\n" +
			"are written under \"Do Next\" in the README.md of the checkpoint. Steps that are\n" +
			"checked off are left out.\n\n" +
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
		ValidArgsFunction: only.complete,
		RunE: func(cmd *cobra.Command, args []string) error {
			all := len(args) == 0 || aCategory(args)
			if all && len(only.statuses) == 0 && !only.archived {
				only.statuses = []string{project.Active}
			}
			notes := cmd.ErrOrStderr()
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
			out := bufio.NewWriter(cmd.OutOrStdout())
			var without []project.Project
			said := 0
			for _, p := range found {
				steps, err := p.Next()
				switch {
				case err != nil:
					unread(notes, p, err)
				case len(steps) == 0:
					without = append(without, p)
				default:
					title(out, &said, "#", p)
					lines(out, steps)
				}
			}
			if len(without) > 0 {
				fmt.Fprintln(notes, "note: no next steps in", text.Inert(someNames(without)))
			}
			return out.Flush()
		},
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
		Long: "Show what got done, by day with the newest first, as it is written in the log.md\n" +
			"of each project. It only reads: /rex-proj-checkpoint writes the log, and so\n" +
			"does \"/rex-proj-vantage write-log\".\n\n" +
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
			notes := cmd.ErrOrStderr()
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
			out := bufio.NewWriter(cmd.OutOrStdout())
			for i, date := range dates {
				if i > 0 {
					fmt.Fprintln(out)
				}
				fmt.Fprintln(out, "#", date)
				said := 1
				for _, d := range days[date] {
					title(out, &said, "##", d.Project)
					lines(out, d.entries)
				}
			}
			return out.Flush()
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
			notes := cmd.ErrOrStderr()
			found, err := only.projects(notes, args)
			if err != nil || len(found) == 0 {
				return orSince(err, args)
			}
			out := bufio.NewWriter(cmd.OutOrStdout())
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
				title(out, &said, "#", p)
				for _, part := range []struct {
					name string
					has  []string
				}{{"Done:", did}, {"Next:", next}, {"Open questions:", open}} {
					if len(part.has) > 0 {
						fmt.Fprintln(out, part.name)
						lines(out, part.has)
					}
				}
			}
			if said == 0 {
				fmt.Fprintln(notes, "note: nothing is logged"+sinceWhen(from))
			}
			return out.Flush()
		},
	}
	only.flags(cmd)
	cmd.Flags().StringVar(&since, "since", "", sinceHelp+" (default: the last workday)")
	completeSince(cmd)
	return cmd
}

// title prints a project's name as a heading, after an empty line for all but the first thing said.
func title(out io.Writer, said *int, level string, p project.Project) {
	if *said > 0 {
		fmt.Fprintln(out)
	}
	*said++
	fmt.Fprintln(out, level, text.Shown(p.FullName()))
}

func lines(out io.Writer, all []string) {
	for _, one := range all {
		fmt.Fprintln(out, one)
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
