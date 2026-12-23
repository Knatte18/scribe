// fetch_test.go tests how pages without a site adapter become markdown, against a local web server.

package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/andybalholm/brotli"
)

// riverText is long enough to pass for an article.
const riverText = "The river Glomma runs from Aursund lake to the sea at Fredrikstad, " +
	"and with its 600 kilometres it is the longest river in Norway."

// riverPage is a web page with an article about a river.
const riverPage = "<html><head><title>Glomma</title></head><body><article><p>" + riverText + "</p></article></body></html>"

// answer is a canned response from a web site.
type answer struct {
	status int
	body   string
}

// answerFrom returns a stand-in for the network that answers from answers, by URL, and with status 404 for others.
func answerFrom(answers map[string]answer) func(*http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		found, ok := answers[req.URL.String()]
		if !ok {
			found = answer{status: http.StatusNotFound}
		}
		return &http.Response{
			StatusCode: found.status,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(found.body)),
		}, nil
	}
}

// readTestdata returns the content of a file in testdata.
func readTestdata(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// compress returns text in the given Content-Encoding, or unchanged when no program here can write that encoding.
func compress(t *testing.T, encoding, text string) []byte {
	t.Helper()
	var compressed bytes.Buffer
	var writer io.WriteCloser
	switch encoding {
	case "gzip":
		writer = gzip.NewWriter(&compressed)
	case "br":
		writer = brotli.NewWriter(&compressed)
	default:
		return []byte(text)
	}
	if _, err := io.WriteString(writer, text); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Bytes()
}

func TestFetchPagesReturnsEachPageInOrderOrSaysWhyNot(t *testing.T) {
	t.Parallel()
	wall := readTestdata(t, "reddit-block-page.html")
	const shortPage = "<html><head><title>Short</title></head><body><article><p>Too short.</p></article></body></html>"
	// The article extraction skips hidden text.
	const hiddenText = `<html><body><div style="display:none"><nav>Menu</nav>` + riverText + `</div><script>run()</script></body></html>`

	// A status of 0 breaks the connection, and an empty rendered means that the browser gets nothing.
	// {url} in want stands for the page's address.
	tests := []struct {
		name     string
		status   int
		encoding string
		body     string
		rendered string
		want     string
	}{
		{"Article", 200, "", riverPage, "Rendered", "# Glomma\n\nSource: {url}\n\n" + riverText},
		{"Gzip", 200, "gzip", riverPage, "Rendered", "# Glomma\n\nSource: {url}\n\n" + riverText},
		{"Brotli", 200, "br", riverPage, "Rendered", "# Glomma\n\nSource: {url}\n\n" + riverText},
		{"Unknown compression", 200, "compress", riverPage, "Rendered", "Rendered"},
		{"Short article", 200, "", shortPage, "Rendered", "Rendered"},
		{"Short article without a browser", 200, "", shortPage, "", "# Short\n\nSource: {url}\n\nToo short."},
		{"Text outside an article", 200, "", hiddenText, "Rendered", "# {url}\n\n" + riverText},
		{"No text at all", 200, "", "<html><body></body></html>", "", "# {url}\n\nCould not extract readable content"},
		{"Missing page", 404, "", riverPage, "Rendered", "# Error fetching {url}\n\nHTTP 404"},
		{"Broken connection", 0, "", "", "Rendered", "# Error fetching {url}\n\n"},
		{"Bot wall that the browser passes", 200, "", wall, "Rendered", "Rendered"},
		{"Bot wall that the browser meets too", 200, "", wall, wall, "# Error fetching {url}\n\nblocked: network-security block"},
		{"Challenge page without visible text", 200, "", readTestdata(t, "reddit-www-interstitial.html"), "",
			"# Error fetching {url}\n\nblocked: bot challenge"},
	}

	bodies := make([][]byte, len(tests))
	for i, tt := range tests {
		bodies[i] = compress(t, tt.encoding, tt.body)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		index, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/"))
		if err != nil || tests[index].status == 0 {
			panic(http.ErrAbortHandler)
		}
		if tests[index].encoding != "" {
			w.Header().Set("Content-Encoding", tests[index].encoding)
		}
		w.WriteHeader(tests[index].status)
		w.Write(bodies[index])
	}))
	t.Cleanup(server.Close)

	urls := make([]string, len(tests))
	rendered := map[string]string{}
	for i, tt := range tests {
		urls[i] = server.URL + "/" + strconv.Itoa(i)
		rendered[urls[i]] = tt.rendered
	}
	f := fetcher{
		do:       httpClient.Do,
		browser:  func(_ context.Context, url string) (string, bool) { return rendered[url], rendered[url] != "" },
		adapters: defaultAdapters(),
	}

	pages := strings.Split(fetchPages(context.Background(), f, urls), "\n\n---\n\n")
	if len(pages) != len(tests) {
		t.Fatalf("got %d pages; want %d", len(pages), len(tests))
	}
	for i, tt := range tests {
		if want := strings.ReplaceAll(tt.want, "{url}", urls[i]); !strings.HasPrefix(pages[i], want) {
			t.Errorf("%s: got %q; want it to start with %q", tt.name, pages[i], want)
		}
	}
}
