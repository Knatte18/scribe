// adapter.go defines site adapters: fetch strategies that read one site better than a generic page fetch does.

package main

import "context"

// siteAdapter is a fetch strategy for one site.
type siteAdapter interface {
	// Matches reports whether url belongs to the adapter's site.
	Matches(url string) bool

	// Fetch returns the content of url as markdown.
	// handled is false when the adapter has no answer for url, and the generic fetch should be tried instead.
	Fetch(ctx context.Context, f fetcher, url string) (out string, handled bool)
}

// defaultAdapters returns the adapters for every supported site.
func defaultAdapters() []siteAdapter {
	return []siteAdapter{redditAdapter{}, hackerNewsAdapter{}}
}
