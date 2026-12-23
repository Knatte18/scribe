// deploy_test.go tests which files update-plugins.sh leaves in an installed plugin,
// on a small repository and home directory of its own.

package main

import (
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUpdatePluginsMirrorsSourceWithoutBuiltProgram(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("update-plugins.sh needs rsync, which Windows lacks")
	}
	script, err := os.ReadFile("../../update-plugins.sh")
	if err != nil {
		t.Fatal(err)
	}

	repo, home := t.TempDir(), t.TempDir()
	installed := filepath.Join(home, "installed", "prowler")
	writeFiles(t, repo, map[string]string{
		"update-plugins.sh":               string(script),
		".claude-plugin/marketplace.json": `{"name": "scribe", "plugins": [{"name": "prowler", "source": "./plugins/prowler"}]}`,
		"plugins/prowler/main.go":         "new source",
		"plugins/prowler/bin/prowler":     "old program from the repository",
		"plugins/prowler/testdata/bin/gh": "stub",
	})
	// rsync takes a file of the same size and modification second as unchanged,
	// so the old source differs from the new one in size.
	writeFiles(t, home, map[string]string{
		".claude/plugins/installed_plugins.json": `{"plugins": {"prowler@scribe": [{"installPath": "` + installed + `"}]}}`,
		"installed/prowler/main.go":              "previous source",
		"installed/prowler/removed.go":           "source the repository no longer has",
		"installed/prowler/bin/prowler":          "old program from the last run",
	})

	cmd := exec.Command("bash", filepath.Join(repo, "update-plugins.sh"))
	cmd.Env = append(os.Environ(), "HOME="+home)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("update-plugins.sh: %v\n%s", err, out)
	}

	want := map[string]string{
		"main.go":         "new source",
		"testdata/bin/gh": "stub",
	}
	if got := readFiles(t, installed); !maps.Equal(got, want) {
		t.Errorf("installed files = %q; want %q", got, want)
	}
}

// writeFiles writes each file under root, given its slash-separated path and its content.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// readFiles returns the content of every file under root by its slash-separated path.
func readFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(tree, path)
		files[path] = string(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}
