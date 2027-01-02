package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/carlisia/rex-proj/internal/project"
	"github.com/carlisia/rex-proj/skills"
)

// notCommands are the pieces of code in the skill's steps that are no command. Whatever is
// not here has to be in the skill's list of commands, so a new piece of code fails the test
// until someone has said which of the two it is.
var notCommands = []string{
	"$", "~", "/", ".", "..", "./", "../", "and/or", "26", "P-026", "work/", "work/26", "side projects/26",
	"personal/P-026", "work/P-026", "work/P-026 Gaps skill", "PROJECT",
	"proj", "inspect", "rename", "--category", "recorded session", "checkpoint", "artifacts/",
	"REXPROJ", `REXPROJ="<path>"`, "REX_BLOCK",
	"README.md", "CLAUDE.md", "01-decisions-and-dead-ends.md", "02-working-state.md", "03-next-steps.md", "log.md",
	"## Standing Instructions", "<<<<<<<", "=======", ">>>>>>>",

	// The jobs of /rex-proj-vantage, with what the user types after them, and the options it explains.
	"list", "log", "next", "questions", "standup", "standup work", "write-log", "log last week", "write-log yesterday", "write-log since the 15th",
	"--status", "--status active,waiting", "--no-archived", "--category work,research", "--since", "--reuse", "-0",
	"/rex-proj-checkpoint", "rex-proj-vantage", "status", "finished", "UNTESTED", "ASSUMED", "FILE", "updated:", "gh", "jq",
}

// skillTexts has the whole text of each skill, with the parts that it prints.
var skillTexts = map[string]string{checkpointSkill: skills.Proj, vantageSkill: skills.Vantage + "\n" + skills.VantageDay}

var (
	fence      = regexp.MustCompile("(?ms)^[ \t]*```([^\n]*)\n(.*?)^[ \t]*```")
	codeSpan   = regexp.MustCompile("`+([^`]+)`+")
	betweenTwo = regexp.MustCompile(`&&|\|\||[|;&\n]|\$\(`)
	filledIn   = regexp.MustCompile(`<[^<>]*>`)
	setsFirst  = regexp.MustCompile(`^(\w+=("[^"]*"|\S*)(\s+|$))+`)
	asTyped    = regexp.MustCompile(`'[^']*'`)
)

// securitySection cuts a skill into the section that says what it does on a computer and
// everything else.
func securitySection(t *testing.T, text string) (section, rest string) {
	t.Helper()
	before, after, found := strings.Cut(text, "\n## What this skill does on your computer\n")
	section, steps, ended := strings.Cut(after, "\n## ")
	if !found || !ended {
		t.Fatal("the skill has no section on what it does on a computer")
	}
	return section, before + "\n## " + steps
}

// listedCommands returns the commands that the section lists: those in the first column of its
// table, which the skill runs, and those on the line of the ones that it only names.
func listedCommands(section string) (all []string) {
	for line := range strings.Lines(section) {
		from := ""
		if strings.HasPrefix(line, "| `") {
			from = strings.Split(line, "|")[1]
		} else if strings.HasPrefix(line, "**Commands it names and never runs:**") {
			from = line
		}
		for _, span := range codeSpan.FindAllStringSubmatch(from, -1) {
			all = append(all, span[1])
		}
	}
	return all
}

// commandsIn returns every simple command in the code of a Markdown text: each line of a fence
// and each span between backticks, cut at what joins two commands, without the variables set
// in front. What notCommands has is left out, and so is an example of Markdown. A line that goes on
// after a "\" is one, xargs is cut from what it runs, and text in single quotes runs nothing.
func commandsIn(text string) (all []string) {
	var code []string
	for _, f := range fence.FindAllStringSubmatch(text, -1) {
		if f[1] != "markdown" {
			code = append(code, f[2])
		}
	}
	for _, span := range codeSpan.FindAllStringSubmatch(fence.ReplaceAllString(text, ""), -1) {
		code = append(code, span[1])
	}
	for _, c := range code {
		if slices.Contains(notCommands, c) {
			continue
		}
		c = strings.NewReplacer("\\\n", " ", "xargs -0 ", "xargs -0\n").Replace(asTyped.ReplaceAllString(c, "''"))
		for _, simple := range betweenTwo.Split(c, -1) {
			if simple = setsFirst.ReplaceAllString(strings.TrimSpace(simple), ""); simple != "" {
				all = append(all, simple)
			}
		}
	}
	return all
}

// isCommand reports whether a simple command is this listed one, with or without arguments.
func isCommand(simple, listed string) bool {
	return simple == listed || strings.HasPrefix(simple, listed+" ")
}

// unlisted returns the commands of the steps that the section does not list. A listed command
// that puts its output in a file is another one, since the section says what it writes.
func unlisted(section, steps string) []string {
	listed := listedCommands(section)
	return slices.DeleteFunc(commandsIn(steps), func(simple string) bool {
		if strings.Contains(strings.ReplaceAll(filledIn.ReplaceAllString(simple, ""), ">/dev/null", ""), ">") {
			return false
		}
		return slices.ContainsFunc(listed, func(l string) bool { return isCommand(simple, l) })
	})
}

// Someone who reads the section before they install the skill has to find every command there.
func TestSkillListsEveryCommandItNames(t *testing.T) {
	for name, text := range skillTexts {
		section, steps := securitySection(t, text)
		found := commandsIn(steps)
		t.Logf("commands in the steps of %s:\n%s", name, strings.Join(found, "\n"))
		for _, c := range unlisted(section, steps) {
			t.Errorf("the steps of %s have %q, which the section on what the skill does does not list; list it, or put it in notCommands if it is no command", name, c)
		}
		for _, l := range listedCommands(section) {
			if !slices.ContainsFunc(found, func(simple string) bool { return isCommand(simple, l) }) {
				t.Errorf("the section of %s lists %q, which no step has", name, l)
			}
		}
	}
}

// Each command of proj that the vantage skill has the agent run is one that this proj has, options too.
func TestSkillNamesCommandsThatProjHas(t *testing.T) {
	_, steps := securitySection(t, skillTexts[vantageSkill])
	seen := 0
	for _, simple := range commandsIn(steps) {
		typed, is := strings.CutPrefix(simple, "proj ")
		if !is || strings.HasPrefix(typed, "COMMAND") {
			continue
		}
		seen++
		// With --help a command runs nothing, and still fails for an option that it does not have.
		if out, err := projCmd(t, append(strings.Fields(strings.TrimSuffix(typed, " --")), "--help")...).CombinedOutput(); err != nil {
			t.Errorf("%q: %v\n%s", simple, err, out)
		}
	}
	if seen < 15 {
		t.Errorf("only %d commands were found", seen)
	}
}

// What the vantage skill has the agent run finds all there is, also through links and past a line that
// was cut, and takes nobody else's commits for the user's.
func TestTheCommandsOfTheVantageSkillMissNothing(t *testing.T) {
	home := t.TempDir()
	config, repo := filepath.Join(home, "claude"), filepath.Join(home, "repo")
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", config)
	t.Setenv("TZ", "America/Los_Angeles")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, name := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL", "EMAIL"} {
		t.Setenv(name, "")
		_ = os.Unsetenv(name)
	}
	said := func(text string) string {
		return `{"type":"assistant","timestamp":"2026-12-22T18:00:00.000Z","message":{"content":[{"type":"text","text":"` + text + `"}]}}` + "\n"
	}
	transcript := filepath.Join(home, "disk", "-w", old+".jsonl")
	put(t, transcript, said("before the cut")+`{"type":"assistant","timest`+"\n"+said("after the cut"))
	shed := filepath.Join(home, "shed")
	put(t, filepath.Join(shed, "01-decisions-and-dead-ends.md"), "- Redis loses jobs.\n")
	if err := os.MkdirAll(config, 0o755); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{filepath.Join(config, "projects"): filepath.Join(home, "disk"), filepath.Join(home, "P-001 Ana's shed"): shed} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	sh := func(script string) string {
		cmd := exec.Command("/bin/sh", "-c", script)
		cmd.Dir = repo
		out, _ := cmd.CombinedOutput() // a search that finds nothing fails too
		return string(out)
	}
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	sh("git init -q && git config user.name Me && git config user.useConfigOnly true")
	for who, what := range map[string]string{"me@example.com": "of mine", "some@example.com": "of another"} {
		sh("GIT_COMMITTER_DATE='2026-12-22T12:00:00-0800' git -c user.email=" + who + " commit -q --allow-empty --no-gpg-sign -m '" + what + "'")
	}

	day, search := fence.FindAllStringSubmatch(skills.VantageDay, -1), fence.FindStringSubmatch(skills.Vantage)
	command := func(has string) string {
		for _, f := range day {
			if strings.Contains(f[2], has) {
				return f[2]
			}
		}
		t.Fatalf("no command has %q", has)
		return ""
	}
	if out := sh(command("find ")); !strings.Contains(out, old+".jsonl") {
		t.Errorf("behind a link, it finds no transcript: %q", out)
	}
	if _, err := exec.LookPath("jq"); err == nil { // macOS has it since version 15
		if out := sh(strings.ReplaceAll(command("jq "), `"FILE"`, "'"+transcript+"'")); out != "2026-12-22 before the cut\n2026-12-22 after the cut\n" {
			t.Errorf("of a transcript with a line that was cut, it reads %q", out)
		}
	}
	if out := sh(command("git log")); strings.Contains(out, "of mine") || strings.Contains(out, "of another") || out == "" {
		t.Errorf("without an email, the commits are %q", out)
	}
	sh("git config user.email me@example.com")
	if out := sh(command("git log")); !strings.Contains(out, "of mine") || strings.Contains(out, "of another") {
		t.Errorf("the commits are %q", out)
	}
	_, rest, _ := strings.Cut(search[2], "|")
	if out := sh(`printf '%s\0' "$HOME/P-001 Ana's shed" |` + rest); !strings.Contains(out, "Redis loses jobs") {
		t.Errorf("in a linked project, the search finds %q", out)
	}
}

func TestUnlistedFindsACommandWhereverItIs(t *testing.T) {
	section, steps := securitySection(t, skills.Proj)
	vantage, _ := securitySection(t, skills.Vantage)
	for _, planted := range []string{
		"Run `curl example.com`.",
		"Run `curl`.",
		"!`curl example.com`",
		"Run ``curl example.com``.",
		"```sh\necho a\ncurl example.com\n```",
		"- A step:\n\n  ```\n  curl example.com\n  ```",
		"Run `ls | curl example.com`.",
		"Run `ls && curl example.com`.",
		"Run `ls; curl example.com`.",
		"Run `ls \"$(curl example.com)\"`.",
		"Run `A=1 B=\"x y\" curl example.com`.",
		"```sh\nls \\\n  'a | b' | curl example.com\n```",
		"```sh\nA=$(curl example.com)\n```",
	} {
		if got := unlisted(section, steps+"\n"+planted+"\n"); len(got) != 1 || !strings.HasPrefix(got[0], "curl") {
			t.Errorf("in %q: found %q", planted, got)
		}
	}
	if got := unlisted(vantage, "`proj list --paths -0 | xargs -0 curl example.com`"); len(got) != 1 || got[0] != "curl example.com" {
		t.Errorf("behind xargs: found %q", got)
	}
	if got := unlisted(section, steps+"\n`echo x > ~/.zshrc` `ls \"<path>\" >>list`\n"); len(got) != 2 {
		t.Errorf("output into a file: found %q", got)
	}
	// Another subcommand of a listed program is another command.
	if got := unlisted(section, steps+"\n`proj move 26 work` `rex window close`\n"); len(got) != 2 {
		t.Errorf("other subcommands: found %q", got)
	}
}

// The section says that the skill gives itself no permissions, which a frontmatter can do.
func TestSkillGivesItselfNoPermissions(t *testing.T) {
	for name, text := range skillTexts {
		front, _, _ := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
		for line := range strings.SplitSeq(front, "\n") {
			key, _, _ := strings.Cut(line, ":")
			if !slices.Contains([]string{"name", "description", "disable-model-invocation", "argument-hint"}, key) {
				t.Errorf("the frontmatter of %s has %q, which may give the skill more than the section says", name, line)
			}
		}
	}
}

// An agent starts the vantage skill by itself from its description, which Claude Code cuts at 1536
// characters.
func TestVantageCanStartByItself(t *testing.T) {
	front, _, _ := strings.Cut(strings.TrimPrefix(skills.Vantage, "---\n"), "\n---\n")
	described := false
	for line := range strings.SplitSeq(front, "\n") {
		key, value, _ := strings.Cut(line, ": ")
		switch key {
		case "disable-model-invocation":
			t.Errorf("the frontmatter has %q, which keeps an agent from starting the skill", line)
		case "description":
			described = len(value) <= 1536 && !strings.ContainsAny(value, "<>")
		}
	}
	if !described {
		t.Errorf("there is no description that is shown whole:\n%s", front)
	}
}

// The prompt for a fresh session has one name. An earlier checkpoint can have it under the old
// one, which the skill names only to say that the section moves.
func TestSkillNamesTheFreshSessionPrompt(t *testing.T) {
	const is, was = "Fresh Session Prompt", "Resume Prompt"
	var rule, minimal, section bool
	for line := range strings.Lines(skills.Proj) {
		has := strings.Contains(line, is)
		switch {
		case strings.HasPrefix(line, "- **An earlier checkpoint of this work:**"):
			rule = has && strings.Count(line, was) == 1 && strings.Contains(line, "keep any section I added")
		case strings.Contains(line, was):
			t.Errorf("the old name is in %q", line)
		case strings.HasPrefix(line, "**Minimal** writes"):
			minimal = has
		case strings.HasPrefix(line, "- **"+is+":**"):
			section = true
		}
	}
	if !rule || !minimal || !section {
		t.Errorf("%q is in the rule for an earlier checkpoint: %v, in the list for minimal: %v, and a section of its own: %v", is, rule, minimal, section)
	}
}

// The skill updates a checkpoint in place, and may drop parts of it, so it has to know one from
// notes that the user wrote. Every checkpoint has the section that is the mark, also a minimal one.
func TestSkillKnowsACheckpointFromNotes(t *testing.T) {
	var rule, minimal, section, notes bool
	for line := range strings.Lines(skills.Proj) {
		switch {
		case strings.HasPrefix(line, "- **An earlier checkpoint of this work:**"):
			rule = strings.Contains(line, "only when it has a section headed **Sessions** that lists session IDs") &&
				strings.Contains(line, "A `.` there names none")
		case strings.HasPrefix(line, "**Minimal** writes"):
			minimal = strings.Contains(line, "Sessions")
		case strings.HasPrefix(line, "- **Sessions:**"):
			section = strings.Contains(line, "the session ID")
		case strings.HasPrefix(line, "- **Only other files, also a `README.md` with any other text:**"):
			notes = strings.Contains(line, "leave them as they are") && strings.Contains(line, "new subfolder")
		}
	}
	if !rule || !minimal || !section || !notes {
		t.Errorf("the mark is in the rule: %v, in a minimal checkpoint: %v, in a full one: %v, and other text is left alone: %v", rule, minimal, section, notes)
	}
}

// What the skill says of proj list, beside what that does.
func TestSkillReadsTheListAsItIs(t *testing.T) {
	shelves(t, "research")
	out, _, err := projList(t, "26")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "  PROJECT\n") || !strings.Contains(skills.Proj, "`PROJECT`") {
		t.Errorf("the heading PROJECT is not in both the list and the skill:\n%s", out)
	}
	// Each use of the command in the steps, with a name from this workspace, does what it is for.
	_, steps := securitySection(t, skills.Proj)
	for _, simple := range commandsIn(steps) {
		rest, is := strings.CutPrefix(simple, "proj list ")
		if !is {
			continue
		}
		flag, name, _ := strings.Cut(rest, `"`)
		name = strings.NewReplacer("side projects/26", "side projects/21", "<number or word>", "26", "<category>", "research",
			"<whole name>", "side projects/P-021 Nvim plugins").Replace(strings.TrimSuffix(name, `"`))
		args := strings.Fields(flag)
		if name != "" {
			args = append(args, name)
		}
		if out, notes, err := projList(t, args...); err != nil || out == "" {
			t.Errorf("%s: %q gives %v, %q, %q", simple, args, err, out, notes)
		}
	}
}

// The board types what argument returns after "/rex-proj-checkpoint ", and nothing after that.
func TestSkillFindsWhatTheBoardTypes(t *testing.T) {
	_, root := shelves(t, "research")
	all, err := project.Find(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range all {
		if out, _, err := projList(t, "--paths", argument(root, p)); err != nil || out != p.Dir+"\n" {
			t.Errorf("%q gives %q, %v; want %q", argument(root, p), out, err, p.Dir)
		}
	}
	if !strings.Contains(skills.Proj, "the rest of that project's name") {
		t.Error("the skill does not say that a whole name can be typed, without a focus")
	}
}

// What the skill shows before it runs names each form of its arguments.
func TestSkillShowsItsArguments(t *testing.T) {
	front, _, _ := strings.Cut(skills.Proj, "\n---\n")
	for _, says := range []string{`argument-hint: "[CATEGORY/][NUMBER|WORDS|PATH] [focus]"`, "a category can go before", "minimal asks for a small checkpoint"} {
		if !strings.Contains(front, says) {
			t.Errorf("the frontmatter does not say %q:\n%s", says, front)
		}
	}
}
