package project

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	logName   = "log.md"
	stepsName = "03-next-steps.md"

	// What the headings start with, in either letter case, under which a checkpoint has these.
	nextSection = "Do Next"
	openSection = "Open Questions"
)

// Day is what a project's log has for one day.
type Day struct {
	Date    string   // as in "2027-01-01"
	Entries []string // each as it is written, in the order of the file
}

// Log returns the days of the project's log from since on, a date as in Day, newest first. Without a
// log.md there are none. Entries that no heading gives a date are an error, which comes with the days.
func (p Project) Log(since string) ([]Day, error) {
	notes, err := notesIn(p.Dir, logName)
	if err != nil {
		return nil, err
	}
	var days []Day
	undated := 0
	for _, b := range blocksOf(notes[logName]) {
		if b.day == "" && listItem.MatchString(b.text) {
			undated++
		}
		if b.day == "" || b.day < since {
			continue
		}
		i := slices.IndexFunc(days, func(d Day) bool { return d.Date == b.day })
		if i < 0 {
			i, days = len(days), append(days, Day{Date: b.day})
		}
		if all := days[i].Entries; len(all) > 0 && b.more(all[len(all)-1]) {
			all[len(all)-1] += "\n" + b.text
		} else {
			days[i].Entries = append(all, b.text)
		}
	}
	slices.SortStableFunc(days, func(a, b Day) int { return cmp.Compare(b.Date, a.Date) })
	if undated > 0 {
		err = fmt.Errorf("its %s has entries under no date, %d of them; a heading such as \"#### 2027-01-01\" gives one", logName, undated)
	}
	return days, err
}

// AskForLogs has the logs of these projects that are off the disk downloaded, so that Log waits for
// them all at once.
func AskForLogs(all []Project) {
	for _, p := range all {
		ahead(filepath.Join(p.Dir, logName))
	}
}

// AskForCheckpoints is AskForLogs for Next.
func AskForCheckpoints(all []Project) {
	for _, p := range all {
		if p.Checkpoint != "" {
			ahead(p.Checkpoint)
		}
	}
}

// Headline returns the result that an entry of a log starts with, its bold sentence, or the whole
// entry as one line when it starts with none.
func Headline(entry string) string {
	entry = strings.Join(strings.Fields(listItem.ReplaceAllString(entry, "")), " ")
	if rest, bold := strings.CutPrefix(entry, "**"); bold {
		if result, _, closed := strings.Cut(rest, "**"); closed && strings.ContainsAny(result[max(0, len(result)-1):], ".!?") {
			return result
		}
	}
	return strings.ReplaceAll(entry, "**", "")
}

// Next returns the steps under "Do Next" in the project's checkpoint, each as it is written.
func (p Project) Next() ([]string, error) { return p.under(nextSection, readmeName) }

// Open returns the open questions and the blockers in the project's checkpoint, each as it is written.
func (p Project) Open() ([]string, error) { return p.under(openSection, readmeName, stepsName) }

// checked is a list item that is done.
var checked = regexp.MustCompile(`^(?:[-*+]|\d+[.)])[ \t]+\[[xX]\][ \t]`)

// under returns what files of the project's checkpoint have under the headings that start with
// section, but for what is checked off: the list items, or else the text. A project without a
// checkpoint has its own README.md. Where that could not be read, the checkpoint is not known either.
func (p Project) under(section string, files ...string) ([]string, error) {
	if p.Away != nil {
		return nil, p.Away
	}
	dir := p.Dir
	if p.Checkpoint != "" {
		dir = filepath.Dir(p.Checkpoint)
	}
	notes, err := notesIn(dir, files...)
	if err != nil {
		return nil, err
	}
	if _, has := notes[readmeName]; !has && p.Checkpoint != "" {
		err = fmt.Errorf("there is no %s in its checkpoint folder, %s", readmeName, dir)
	}
	var items, rest []string
	for _, name := range files {
		var above block // the last one that is not more of a list item
		for _, b := range blocksOf(notes[name]) {
			if !startsFold(b.section, section) {
				continue
			}
			if b.section != above.section || !listItem.MatchString(above.text) || !b.more(above.text) {
				above = b
			}
			switch {
			case checked.MatchString(above.text):
			case listItem.MatchString(above.text):
				items = append(items, b.text)
			default:
				rest = append(rest, b.text)
			}
		}
	}
	if items != nil {
		return items, err
	}
	return rest, err
}

// startsFold reports whether a heading starts with these words, in either letter case.
func startsFold(heading, words string) bool {
	return len(heading) >= len(words) && strings.EqualFold(heading[:len(words)], words)
}
