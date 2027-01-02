package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

// mallocs returns how many pieces of memory something takes: a count, which a busy computer leaves as
// it is, and which grows with each project that is compared and each look at the disk.
func mallocs(do func()) float64 {
	var was, is runtime.MemStats
	runtime.ReadMemStats(&was)
	do()
	runtime.ReadMemStats(&is)
	return float64(is.Mallocs - was.Mallocs)
}

// fill makes projects with a title and a number each in a category.
func (w *world) fill(category string, count int) {
	w.t.Helper()
	for n := range count {
		dir := filepath.Join(os.Getenv("REXPROJ"), category, fmt.Sprintf("P-%03d %s %d", n+1, category, n))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			w.t.Fatal(err)
		}
	}
}

// The user waits for Tab. What it takes grows with the projects, and not with their pairs: it is 4 times
// as much for 4 times as many, where the pairs are 16 times as many.
func TestTabGrowsWithTheProjects(t *testing.T) {
	took := func(count int) float64 {
		w := newWorld(t)
		w.fill("work", count)
		return mallocs(func() {
			if got, _ := completeProject(nil, nil, ""); len(got) < count {
				t.Errorf("offers %d of %d", len(got), count)
			}
		})
	}
	took(1) // what is made once is not counted
	if few, many := took(100), took(400); many > 8*few {
		t.Errorf("4 times as many projects take %.1f times as much", many/few)
	}
}

// A name without a title that is a part of another name is offered with its category, whatever the number
// of the other one is.
func TestTabKnowsANameInAnother(t *testing.T) {
	w := newWorld(t)
	w.filed("work", "work/P-003-", "work/P-007 as P-003-b")
	got, _ := completeProject(nil, nil, "P-003")
	if want := []string{"P-007 as P-003-b", "work/P-003-", "P-001 x"}; !slices.Equal(got, want) {
		t.Errorf("offers %q, want %q", got, want)
	}
}

// Each project that "proj move --all" moves is looked for among those of its new category, and not among
// all others again.
func TestAMoveLeavesTheOtherCategoriesAlone(t *testing.T) {
	took := func(moved, others int) float64 {
		w := newWorld(t)
		w.fill("home", moved)
		w.fill("side", others)
		w.filed("home", "work")
		return mallocs(func() {
			if _, _, err := ran(moveCmd(), "--all", "home/", "work"); err != nil {
				t.Error(err)
			}
		})
	}
	took(1, 1) // what is made once is not counted
	if few, many := took(20, 10), took(20, 300); many > 2*few {
		t.Errorf("20 moves take %.1f times as much with 300 other projects as with 10", many/few)
	}
}
