package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The line that the help gives for the session at hand has to work in the bash of macOS, 3.2.
func TestBashLoadsCompletionAsItsHelpSays(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip(err)
	}
	if _, err := os.Stat("/bin/bash"); err == nil {
		bash = "/bin/bash"
	}
	help, err := projCmd(t, "completion", "bash", "--help").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, help)
	}
	_, rest, _ := strings.Cut(string(help), "current shell session:")
	line, _, _ := strings.Cut(strings.TrimSpace(rest), "\n")
	// A later bash loads <(...) as well, so there the run below cannot fail for it.
	if line == "" || strings.Contains(line, "<(") {
		t.Errorf("the help says to run %q", line)
	}

	proj := projCmd(t)
	folder := t.TempDir()
	script := "#!/bin/sh\nexec '" + proj.Path + "' '-test.run=^TestProj$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(folder, "proj"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "--norc", "-c", line+"\ncomplete -p proj")
	cmd.Env = append(proj.Env, "PATH="+folder+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "__start_proj") {
		t.Errorf("after %s: %v\n%s", line, err, out)
	}
}

// Every Mac has zsh, and not every Mac has Homebrew.
func TestZshLoadsCompletionInANewShellAsItsHelpSays(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip(err)
	}
	help, err := projCmd(t, "completion", "zsh", "--help").CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, help)
	}
	before, rest, _ := strings.Cut(string(help), "current shell session:")
	_, always, _ := strings.Cut(rest, "every new session")
	var lines []string
	for line := range strings.Lines(before + always) {
		if strings.HasPrefix(line, "\t") {
			lines = append(lines, strings.TrimSpace(line))
		}
	}

	proj, folder, home := projCmd(t), t.TempDir(), t.TempDir()
	script := "#!/bin/sh\nexec '" + proj.Path + "' '-test.run=^TestProj$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(folder, "proj"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		cmd := exec.Command(zsh, args...)
		cmd.Env = append(proj.Env, "HOME="+home, "ZDOTDIR="+home, "PATH="+folder+":/usr/bin:/bin")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("-f", "-e", "-c", strings.Join(lines, "\n")); err != nil || out != "" {
		t.Errorf("%q: %v\n%s", lines, err, out)
	}
	if out, err := run("-i", "-c", "print $_comps[proj]"); err != nil || !strings.Contains(out, "_proj") {
		t.Errorf("a new shell after %q: %v\n%s", lines, err, out)
	}
}

// rex-proj is for macOS, so its help has one command for each shell and no steps for another system.
func TestCompletionHelpIsForMacOSAlone(t *testing.T) {
	for shell, command := range map[string]string{
		"bash": "proj completion bash > $(brew --prefix)/etc/bash_completion.d/proj",
		"zsh":  "echo 'source <(proj completion zsh)' >> ~/.zshrc",
		"fish": "proj completion fish > ~/.config/fish/completions/proj.fish",
	} {
		help, err := projCmd(t, "completion", shell, "--help").CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, help)
		}
		if text := string(help); strings.Contains(text, "Linux") || strings.Count(text, "proj completion "+shell+" > ") > 1 ||
			!strings.Contains(text, "execute once:\n\n\t"+command+"\n\nYou will need to start a new shell") {
			t.Errorf("%s:\n%s", shell, text)
		}
	}
}
