// fetcher.go defines the network and browser access that fetching code gets passed in,
// so that it can run without either.

package main

import (
	"context"
	"net/http"
)

// fetcher holds the outside operations a fetch needs.
// do and browser must both be set.
type fetcher struct {
	// do sends an HTTP request and follows redirects.
	do func(*http.Request) (*http.Response, error)

	// browser returns the content of url as markdown, as a browser renders it, and reports whether there was any.
	browser func(ctx context.Context, url string) (string, bool)

	// adapters are tried in order, and may be empty.
	adapters []siteAdapter
}
