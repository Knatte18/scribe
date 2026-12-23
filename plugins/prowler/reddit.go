// reddit.go implements the site adapter for Reddit.
// It reads through the OAuth API when credentials are set, and otherwise from the public .rss feed.

package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

// redditHostPattern matches Reddit URLs on the bare, www and old hosts.
var redditHostPattern = regexp.MustCompile(`^https?://(www\.|old\.)?reddit\.com`)

// maxTopComments is the most top-level comments shown for one thread, and the most replies shown under one comment.
const maxTopComments = 20

// redditAdapter is the site adapter for Reddit.
type redditAdapter struct{}

// Matches reports whether url points at Reddit.
func (redditAdapter) Matches(url string) bool {
	return redditHostPattern.MatchString(url)
}

// Fetch returns the Reddit page at url as markdown, or markdown that says why each way to read it failed.
// handled is always true.
func (redditAdapter) Fetch(ctx context.Context, f fetcher, url string) (out string, handled bool) {
	var failures []string

	_, _, missing := redditCredentials()
	if len(missing) == 0 {
		out, err := fetchRedditOAuthThread(ctx, f, url)
		if err == nil {
			return out, true
		}
		failures = append(failures, fmt.Sprintf("- Tier 1 (Reddit OAuth API): %s", err))
	} else {
		failures = append(failures, fmt.Sprintf("- Tier 1 (Reddit OAuth API): skipped, missing environment variables: %s", strings.Join(missing, ", ")))
	}

	out, err := fetchRedditRSS(ctx, f, url)
	if err == nil {
		return out, true
	}
	failures = append(failures, fmt.Sprintf("- Tier 2 (Reddit RSS): %s", err))

	// Reddit can answer a headless browser that follows a failed request with a hard block of the IP address,
	// so the URL must not go on to the generic fetch.
	return errorResult(url, strings.Join(failures, "\n")), true
}
