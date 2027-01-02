package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A long list leaves its buffer in pieces, and a piece can end inside a letter.
func TestALongListKeepsItsLetters(t *testing.T) {
	w := newWorld(t)
	root := w.filed("work", "work")
	want := "STATUS  PROJECT\n"
	for n := 101; n < 161; n++ {
		name := fmt.Sprintf("P-%d %s", n, strings.Repeat("日本語", 20))
		if err := os.Mkdir(filepath.Join(root, "work", name), 0o755); err != nil {
			t.Fatal(err)
		}
		want += "-       work/" + name + "\n"
	}
	if out, err := projCmd(t, "list", "work/").Output(); err != nil || string(out) != want {
		t.Errorf("%d characters are broken, %v", strings.Count(string(out), "\uFFFD"), err)
	}
}
