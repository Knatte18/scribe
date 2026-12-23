// browser_test.go tests the browser fetch with the machine's own Chrome, against a local web server.

package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchWithBrowserReturnsTextThatAScriptWrites(t *testing.T) {
	t.Parallel()
	if findChromeExecutable() == "" {
		t.Skip("no Chrome on this machine")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `<html><head><title>Glomma</title></head><body><article><p id="text"></p></article>`+
			`<script>document.getElementById("text").textContent = "`+riverText+`"</script></body></html>`)
	}))
	t.Cleanup(server.Close)

	got, ok := fetchWithBrowser(context.Background(), server.URL)
	if want := "# Glomma\n\nSource: " + server.URL + "\n\n" + riverText; !ok || got != want {
		t.Errorf("got %q, %v; want %q, true", got, ok, want)
	}
}
