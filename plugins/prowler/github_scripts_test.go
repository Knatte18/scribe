// github_scripts_test.go tests the GitHub scripts with the real gh and curl, against a local stand-in for GitHub.

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitHubRefusal returns the answer GitHub's API gives when it refuses a request with status.
func gitHubRefusal(status int) answer {
	return answer{status, fmt.Sprintf(`{"message": %q, "status": "%d"}`, http.StatusText(status), status)}
}

// gitHubAPIAnswers maps requests to GitHub's API to their answers.
// A key that starts with "raw " is a request for a file's bytes instead of its description.
var gitHubAPIAnswers = map[string]answer{
	"/repos/acme/small/git/trees/HEAD?recursive=1": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "1", "path": "intro.md"},
		{"type": "tree", "sha": "2", "path": "src"},
		{"type": "blob", "sha": "3", "path": "src/main.go"},
		{"type": "commit", "sha": "4", "path": "submodule"}]}`},

	"/repos/acme/big/git/trees/HEAD?recursive=1": {200, `{"truncated": true, "tree": [
		{"type": "blob", "sha": "1", "path": "root.txt"}]}`},
	"/repos/acme/big/git/trees/HEAD": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "1", "path": "root.txt"},
		{"type": "tree", "sha": "a", "path": "a"},
		{"type": "tree", "sha": "b", "path": "b"}]}`},
	"/repos/acme/big/git/trees/a?recursive=1": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "5", "path": "deep/a.txt"}]}`},
	"/repos/acme/big/git/trees/b?recursive=1":      {200, `{"truncated": true, "tree": []}`},
	"/repos/acme/big/git/trees/HEAD:b?recursive=1": {200, `{"truncated": true, "tree": []}`},
	"/repos/acme/big/git/trees/b": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "6", "path": "b.txt"},
		{"type": "tree", "sha": "x", "path": "x"}]}`},
	"/repos/acme/big/git/trees/HEAD:b": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "6", "path": "b.txt"},
		{"type": "tree", "sha": "x", "path": "x"}]}`},
	"/repos/acme/big/git/trees/x?recursive=1": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "7", "path": "x.txt"}]}`},

	"/repos/acme/refusing/git/trees/HEAD?recursive=1": {200, `{"truncated": true, "tree": []}`},
	"/repos/acme/refusing/git/trees/HEAD": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "1", "path": "root.txt"},
		{"type": "tree", "sha": "a", "path": "a"}]}`},
	"/repos/acme/refusing/git/trees/a?recursive=1": gitHubRefusal(403),

	"/repos/acme/huge/git/trees/HEAD?recursive=1": {200, `{"truncated": true, "tree": []}`},
	"/repos/acme/huge/git/trees/HEAD": {200, `{"truncated": true, "tree": [
		{"type": "blob", "sha": "1", "path": "root.txt"}]}`},

	"/repos/acme/odd/git/trees/HEAD?recursive=1": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "1", "path": "one\ntwo.txt"}]}`},
	"/repos/acme/odd/git/trees/HEAD:a": {200, `{"truncated": false, "tree": [
		{"type": "blob", "sha": "1", "path": "other.txt"}]}`},

	"/repos/acme/private/contents/notes.txt":       {200, `{"type": "file"}`},
	"raw /repos/acme/private/contents/notes.txt":   {200, "private notes\n\n"},
	"/repos/acme/private/contents/docs":            {200, `[{"type": "file", "path": "docs/a.md"}]`},
	"raw /repos/acme/private/contents/docs":        {200, `[{"type": "file", "path": "docs/a.md"}]`},
	"/repos/acme/private/contents/refused.txt":     {200, `{"type": "file"}`},
	"raw /repos/acme/private/contents/refused.txt": gitHubRefusal(403),
	"/repos/acme/public/contents/broken.txt":       {200, `{"type": "file"}`},
	"raw /repos/acme/public/contents/broken.txt":   {200, "the whole file"},

	"/repos/acme/alpha": {200, `{"full_name": "acme/alpha"}`},
	"/repos/acme/beta":  {200, `{"full_name": "acme/beta"}`},
	"/search/code?per_page=100&q=widget repo:acme/alpha": {200, `{"total_count": 1, "incomplete_results": false, "items": [
		{"path": "src/a.go", "repository": {"full_name": "acme/alpha"}, "text_matches": [{"fragment": "a\n\twidget"}]}]}`},
	"/search/code?per_page=100&q=widget repo:acme/beta": {200, `{"total_count": 250, "incomplete_results": false, "items": [
		{"path": "b.md", "repository": {"full_name": "acme/beta"}}]}`},
	"/search/code?per_page=100&q=slow repo:acme/alpha": {200, `{"total_count": 1, "incomplete_results": false, "items": [
		{"path": "src/a.go", "repository": {"full_name": "acme/alpha"}}]}`},
	"/search/code?per_page=100&q=slow repo:acme/beta": {200, `{"total_count": 0, "incomplete_results": true, "items": []}`},
	"/search/code?per_page=100&q=limited repo:acme/alpha": {200, `{"total_count": 1, "incomplete_results": false, "items": [
		{"path": "src/a.go", "repository": {"full_name": "acme/alpha"}}]}`},
	"/search/code?per_page=100&q=limited repo:acme/beta":  gitHubRefusal(403),
	"/search/code?per_page=100&q=widget repo:acme/absent": {200, `{"total_count": 0, "incomplete_results": false, "items": []}`},
	"/search/code?per_page=100&q=tab repo:acme/alpha": {200, `{"total_count": 1, "incomplete_results": false, "items": [
		{"path": "one\ttwo.txt", "repository": {"full_name": "acme/alpha"}}]}`},
}

// serveGitHubAPI answers a request to GitHub's API with its canned answer, and refuses one that has none.
func serveGitHubAPI(w http.ResponseWriter, r *http.Request) {
	key, err := url.QueryUnescape(r.URL.RequestURI())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if r.Header.Get("Accept") == "application/vnd.github.raw" {
		key = "raw " + key
	}
	found, ok := gitHubAPIAnswers[key]
	if !ok || r.Method != http.MethodGet {
		found = gitHubRefusal(404)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(found.status)
	io.WriteString(w, found.body)
}

// serveRawFiles answers for the host that serves the files of public repositories.
func serveRawFiles(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/acme/public/HEAD/data.bin":
		io.WriteString(w, "a\x00b\nno newline at the end")
	case "/acme/public/HEAD/a":
		io.WriteString(w, "another file")
	case "/acme/public/HEAD/broken.txt":
		w.Header().Set("Content-Length", "14")
		io.WriteString(w, "the wh")
		w.(http.Flusher).Flush()
		panic(http.ErrAbortHandler)
	default:
		http.Error(w, "404: Not Found", http.StatusNotFound)
	}
}

// startFakeGitHub starts a local GitHub and returns the environment that makes gh and curl use it.
func startFakeGitHub(t *testing.T) []string {
	t.Helper()
	directory := t.TempDir()

	// gh speaks plain HTTP over the socket, also for an https address.
	socket := filepath.Join(directory, "api")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	api := httptest.NewUnstartedServer(http.HandlerFunc(serveGitHubAPI))
	api.Listener.Close()
	api.Listener = listener
	api.Start()
	t.Cleanup(api.Close)

	rawFiles := httptest.NewTLSServer(http.HandlerFunc(serveRawFiles))
	t.Cleanup(rawFiles.Close)

	configs := map[string]string{
		"config.yml": "version: \"1\"\nhttp_unix_socket: " + socket + "\n",
		".curlrc": "insecure\nnoproxy = \"*\"\n" +
			"connect-to = \"raw.githubusercontent.com:443:" + rawFiles.Listener.Addr().String() + "\"\n",
	}
	for name, content := range configs {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return append(os.Environ(), "GH_CONFIG_DIR="+directory, "CURL_HOME="+directory, "GH_TOKEN=test-token", "GH_HOST=",
		"CLICOLOR_FORCE=", "GH_FORCE_TTY=")
}

func TestGitHubScripts(t *testing.T) {
	t.Parallel()
	environment := startFakeGitHub(t)

	// A run without wantStderr must succeed in silence.
	tests := []struct {
		name       string
		command    string
		args       []string
		wantStdout string
		wantStderr string
		wantExit   int
	}{
		{"Tree lists files but no directories or submodules", "github-tree.sh", []string{"acme/small"},
			"intro.md\nsrc/main.go\n", "", 0},
		{"Tree reads a cut-off listing directory by directory", "github-tree.sh", []string{"acme/big"},
			"root.txt\na/deep/a.txt\nb/b.txt\nb/x/x.txt\n", "", 0},
		{"Tree of a directory has paths from the root", "github-tree.sh", []string{"acme/big", "/b/"},
			"b/b.txt\nb/x/x.txt\n", "", 0},
		{"Tree lists only a directory's own entries", "github-tree.sh", []string{"--children", "acme/big"},
			"root.txt\na/\nb/\n", "", 0},
		{"Tree refused halfway prints no part of the list", "github-tree.sh", []string{"acme/refusing"},
			"", "HTTP 403", 1},
		{"Tree fails when one directory is cut off", "github-tree.sh", []string{"acme/huge"},
			"", "truncated", 1},
		{"Tree fails above the entry limit", "github-tree.sh", []string{"--max-entries", "1", "acme/small"},
			"", "exceeds 1 entries", 1},
		{"Tree fails for a path that would span two lines", "github-tree.sh", []string{"acme/odd"},
			"", `one\ntwo.txt`, 1},
		{"Tree refuses a path that a URL would cut off", "github-tree.sh", []string{"acme/odd", "a#b"},
			"", "'#'", 1},

		{"Read copies a public file byte for byte", "github-read.sh", []string{"acme/public", "data.bin"},
			"a\x00b\nno newline at the end", "", 0},
		{"Read gets a private file from the API", "github-read.sh", []string{"acme/private", "notes.txt"},
			"private notes\n\n", "", 0},
		{"Read starts over after a broken connection", "github-read.sh", []string{"acme/public", "broken.txt"},
			"the whole file", "", 0},
		{"Read fails for a missing file", "github-read.sh", []string{"acme/private", "absent.txt"},
			"", "HTTP 404", 1},
		{"Read fails when the content is refused", "github-read.sh", []string{"acme/private", "refused.txt"},
			"", "HTTP 403", 1},
		{"Read fails for a directory", "github-read.sh", []string{"acme/private", "docs"},
			"", "is a directory", 1},
		{"Read refuses a path that a URL would cut off", "github-read.sh", []string{"acme/public", "a#b"},
			"", "'#'", 1},

		{"Search says when there are more matches", "github-code-search.sh", []string{"widget", "acme/alpha", "acme/beta"},
			"acme/alpha\tsrc/a.go\ta widget\nacme/beta\tb.md\t\n", "showing 1 of 250", 0},
		{"Search fails when a later result is incomplete", "github-code-search.sh", []string{"slow", "acme/alpha", "acme/beta"},
			"", "partial result", 1},
		{"Search fails when a later search is refused", "github-code-search.sh", []string{"limited", "acme/alpha", "acme/beta"},
			"", "HTTP 403", 1},
		{"Search fails for a repository that does not exist", "github-code-search.sh", []string{"widget", "acme/absent"},
			"", "not found", 1},
		{"Search fails for a path that would add a field", "github-code-search.sh", []string{"tab", "acme/alpha"},
			"", `one\ttwo.txt`, 1},
		{"Search refuses a qualifier GitHub would drop", "github-code-search.sh", []string{"widget repo:acme/beta", "acme/alpha"},
			"", "must not contain 'repo:'", 1},
		{"Search refuses a query that matches every file", "github-code-search.sh", []string{" ", "acme/alpha"},
			"", "must not be empty", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			command := exec.Command("bash", append([]string{filepath.Join("scripts", tt.command)}, tt.args...)...)
			command.Env = environment
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr

			err := command.Run()
			var exitError *exec.ExitError
			if err != nil && !errors.As(err, &exitError) {
				t.Fatal(err)
			}
			if got := command.ProcessState.ExitCode(); got != tt.wantExit {
				t.Errorf("exit code = %d; want %d", got, tt.wantExit)
			}
			if stdout.String() != tt.wantStdout {
				t.Errorf("stdout = %q; want %q", stdout.String(), tt.wantStdout)
			}
			if tt.wantStderr == "" && stderr.Len() > 0 || !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr = %q; want %q in it", stderr.String(), tt.wantStderr)
			}
		})
	}
}
