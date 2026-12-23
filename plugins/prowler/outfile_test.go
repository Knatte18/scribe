// outfile_test.go tests where fetched content is written.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The test is not parallel, because it changes the working directory.
func TestWriteOutputMakesANewFileInTheScratchDirectory(t *testing.T) {
	directory := t.TempDir()
	t.Chdir(directory)

	tests := []struct {
		url        string
		wantPrefix string
	}{
		{"https://www.Example.com/Some/Path", "prowler-www-example-com-some-"},
		{"https://www.Example.com/Some/Path", "prowler-www-example-com-some-"},
		{"https://example.com/..%2F..%2Foutside", "prowler-example-com-"},
		{"../../outside", "prowler-page-"},
		{"https://" + strings.Repeat("a", 300) + ".com/", "prowler-" + strings.Repeat("a", 40) + "-"},
	}
	paths := make([]string, len(tests))
	for i, tt := range tests {
		path, err := writeOutput(tt.url, "content "+string(rune('a'+i)))
		if err != nil {
			t.Fatalf("writeOutput(%q): %v", tt.url, err)
		}
		if filepath.Dir(path) != filepath.Join(directory, ".scratch") || !strings.HasPrefix(filepath.Base(path), tt.wantPrefix) {
			t.Errorf("writeOutput(%q) = %q; want a file in .scratch that starts with %q", tt.url, path, tt.wantPrefix)
		}
		paths[i] = path
	}

	// Read after the last write, since a later file could have replaced an earlier one.
	for i, path := range paths {
		content, err := os.ReadFile(path)
		if want := "content " + string(rune('a'+i)); err != nil || string(content) != want {
			t.Errorf("%s holds %q, %v; want %q", path, content, err, want)
		}
	}
}
