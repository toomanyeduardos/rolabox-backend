package checks

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// repoRoot is where the repo starts, seen from this package's folder, where Go runs its tests.
const repoRoot = "../.."

// readRepo returns the text of every file in the repo that keep accepts, by its path from the root.
func readRepo(t *testing.T, keep func(path string) bool) map[string]string {
	t.Helper()

	files := map[string]string{}
	err := filepath.WalkDir(repoRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)

		if entry.IsDir() {
			// Git's own files, an editor's settings and downloaded tools aren't ours to check.
			if name == "bin" || (name != "." && strings.HasPrefix(entry.Name(), ".") && entry.Name() != ".github") {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || !keep(name) {
			return nil
		}

		text, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[name] = string(text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
