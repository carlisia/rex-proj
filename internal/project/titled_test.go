package project

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A folder with another title is compared with no other folder on the disk. The pieces of memory tell, on
// a busy computer too: they are those of the list of folders, and of one comparison of two for each.
func TestTitledComparesNoFolderWithAnotherTitle(t *testing.T) {
	const folderCount = 300
	root := t.TempDir()
	dir := ""
	for n := range folderCount {
		dir = filepath.Join(root, "work", fmt.Sprintf("P-%03d thing %d", n+1, n))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	count := func(do func()) uint64 {
		var was, is runtime.MemStats
		runtime.ReadMemStats(&was)
		do()
		runtime.ReadMemStats(&is)
		return is.Mallocs - was.Mallocs
	}
	list := count(func() { _, _ = folders(root) })
	comparison := count(func() { Same(dir+" gone", dir) })
	looked := count(func() {
		if twin, err := Titled(root, "thing 299", dir); twin != "" || err != nil {
			t.Errorf("twin = %q, %v", twin, err)
		}
	})
	if each := float64(looked-list) / folderCount / float64(comparison); each > 1.5 {
		t.Errorf("it takes %.1f comparisons for each folder", each)
	}
}
