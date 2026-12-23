// outfile.go writes fetched content to a new file whose name tells which page it came from.

package main

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// nonAlphanumericRun matches the characters that a slug replaces with a hyphen.
var nonAlphanumericRun = regexp.MustCompile(`[^a-z0-9]+`)

// slugForURL returns a short name for rawURL that is safe in a filename, built from its host and first path segment.
// Two URLs may share a slug, and it is "page" when rawURL gives nothing to build on.
func slugForURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "page"
	}

	parts := []string{parsed.Host}
	for _, segment := range strings.Split(parsed.Path, "/") {
		if segment != "" {
			parts = append(parts, segment)
			break
		}
	}
	joined := strings.ToLower(strings.Join(parts, "-"))

	slug := nonAlphanumericRun.ReplaceAllString(joined, "-")
	slug = strings.Trim(slug, "-")

	const maxSlugLength = 40
	if len(slug) > maxSlugLength {
		slug = strings.Trim(slug[:maxSlugLength], "-")
	}

	if slug == "" {
		return "page"
	}
	return slug
}

// writeOutput writes content to a new file under .scratch in the working directory and returns its absolute path.
// The filename holds a slug of firstURL.
func writeOutput(firstURL, content string) (string, error) {
	const scratchDir = ".scratch"
	if err := os.MkdirAll(scratchDir, 0o755); err != nil {
		return "", err
	}

	pattern := "prowler-" + slugForURL(firstURL) + "-*.md"
	file, err := os.CreateTemp(scratchDir, pattern)
	if err != nil {
		return "", err
	}

	if _, err := file.WriteString(content); err != nil {
		file.Close()
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}

	return filepath.Abs(file.Name())
}
