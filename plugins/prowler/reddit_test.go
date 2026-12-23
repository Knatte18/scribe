// reddit_test.go tests how Reddit pages become markdown, and how requests keep to Reddit's rate limit,
// with canned answers from Reddit.
// Its tests are not parallel, because they change environment variables and state the whole process shares.

package main

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// startFreshReddit gives the test a rate limiter and a token cache of its own, and the given credentials.
func startFreshReddit(t *testing.T, clientID, clientSecret string) {
	t.Helper()
	limiter, tokens := redditRSSLimit, redditTokens
	t.Cleanup(func() { redditRSSLimit, redditTokens = limiter, tokens })
	redditRSSLimit, redditTokens = newRedditRSSLimiter(), &redditTokenCache{}

	t.Setenv("PROWLER_REDDIT_CLIENT_ID", clientID)
	t.Setenv("PROWLER_REDDIT_CLIENT_SECRET", clientSecret)
	t.Setenv("PROWLER_REDDIT_USER_AGENT", "")
}

// redditFetcher returns a fetcher whose requests go to do, and which fails the test when it opens the browser.
func redditFetcher(t *testing.T, do func(*http.Request) (*http.Response, error)) fetcher {
	t.Helper()
	return fetcher{
		do: do,
		browser: func(_ context.Context, url string) (string, bool) {
			t.Errorf("the browser was opened for %s", url)
			return "", false
		},
		adapters: defaultAdapters(),
	}
}

func TestRedditPagesComeFromTheAPIOrTheFeed(t *testing.T) {
	const threadURL = "https://www.reddit.com/r/golang/comments/abc123/idiomatic_errors/"
	const threadFeedURL = threadURL + ".rss"
	const threadAPIURL = "https://oauth.reddit.com/r/golang/comments/abc123/idiomatic_errors/?raw_json=1&limit=100&depth=2"
	threadFeed := answer{200, readTestdata(t, "reddit-thread.rss")}
	wall := readTestdata(t, "reddit-block-page.html")

	// The API accepts only the client id "right-id" with the secret "right-secret".
	tests := []struct {
		name         string
		url          string
		clientID     string
		clientSecret string
		answers      map[string]answer
		want         []string
		reject       []string
	}{
		{
			name: "Thread from the API", url: threadURL, clientID: "right-id", clientSecret: "right-secret",
			answers: map[string]answer{threadAPIURL: {200, readTestdata(t, "reddit-thread.json")}},
			want:    []string{readTestdata(t, "reddit-thread-golden.md")},
			reject:  []string{"top_author_20"},
		},
		{
			name: "Thread from the feed", url: "http://old.reddit.com/r/golang/comments/abc123/idiomatic_errors?sort=new",
			answers: map[string]answer{threadFeedURL: threadFeed},
			want: []string{
				"# Small Projects\n\nReddit | r/golang | by u/AutoModerator\n\n" +
					"Source: http://old.reddit.com/r/golang/comments/abc123/idiomatic_errors?sort=new\n\n" +
					"This is the weekly thread for Small Projects.\n\nThe point of this thread",
				"[r/golang](https://www.reddit.com/r/golang) mods",
				"## Comments\n\n**u/cansofgrease**:\nProject Name: Pingularity\n\nWebsite: https://pingularity.dev\n\n",
				"\n- Single-binary, no dependencies",
				"**u/realPanditJi**:\n", "**u/SovereignZ3r0**:\n", "**u/mrehanabbasi**:\n",
			},
			reject: []string{"submitted by", "[link]"},
		},
		{
			name: "Subreddit from the feed", url: "https://reddit.com/r/golang",
			answers: map[string]answer{"https://www.reddit.com/r/golang/.rss": {200, readTestdata(t, "reddit-listing.rss")}},
			want: []string{
				"# The Go Programming Language\n\nSource: https://reddit.com/r/golang\n\n" +
					"- Small Projects by u/AutoModerator: https://www.reddit.com/r/golang/comments/1vxc255/small_projects/\n",
				"- Excessive nil pointer checks in Go by u/ynotvim: " +
					"https://www.reddit.com/r/golang/comments/1vx8uvc/excessive_nil_pointer_checks_in_go/",
			},
		},
		{
			name: "Feed when the API refuses the credentials", url: threadURL, clientID: "wrong-id", clientSecret: "wrong-secret",
			answers: map[string]answer{threadFeedURL: threadFeed},
			want:    []string{"# Small Projects\n"},
		},
		{
			name: "Failure does not show the credentials", url: threadURL, clientID: "wrong-id", clientSecret: "wrong-secret",
			want:   []string{"# Error fetching " + threadURL, "Tier 1", "401", "Tier 2", "404"},
			reject: []string{"wrong-id", "wrong-secret"},
		},
		{
			name: "Bot walls with status 200", url: threadURL, clientID: "right-id", clientSecret: "right-secret",
			answers: map[string]answer{threadAPIURL: {200, wall}, threadFeedURL: {200, wall}},
			want:    []string{"# Error fetching " + threadURL, "json", "a feed", "network-security block"},
			reject:  []string{"<"},
		},
		{
			name: "Bot wall with status 403", url: threadURL,
			answers: map[string]answer{threadFeedURL: {403, wall}},
			want: []string{
				"# Error fetching " + threadURL, "PROWLER_REDDIT_CLIENT_ID, PROWLER_REDDIT_CLIENT_SECRET", "network-security block",
			},
			reject: []string{"<"},
		},
		{
			name: "Feed of a page that does not exist", url: "https://www.reddit.com/r/absent/",
			answers: map[string]answer{"https://www.reddit.com/r/absent/.rss": {200, readTestdata(t, "reddit-rss-notfound.rss")}},
			want:    []string{"# Error fetching https://www.reddit.com/r/absent/"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startFreshReddit(t, tt.clientID, tt.clientSecret)
			answerPage := answerFrom(tt.answers)
			f := redditFetcher(t, func(req *http.Request) (*http.Response, error) {
				// Reddit limits a request that poses as a browser much harder.
				if got := req.Header.Get("User-Agent"); got != "prowler/1.0" {
					t.Errorf("User-Agent for %s = %q; want %q", req.URL, got, "prowler/1.0")
				}
				if req.URL.String() == "https://www.reddit.com/api/v1/access_token" {
					id, secret, _ := req.BasicAuth()
					token := answer{401, `{"error": "invalid_grant"}`}
					if id == "right-id" && secret == "right-secret" {
						token = answer{200, `{"access_token": "right-token", "expires_in": 3600}`}
					}
					return answerFrom(map[string]answer{req.URL.String(): token})(req)
				}
				if req.URL.Host == "oauth.reddit.com" && req.Header.Get("Authorization") != "bearer right-token" {
					return answerFrom(nil)(req)
				}
				return answerPage(req)
			})

			got := fetchPage(context.Background(), f, tt.url)
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("got %q; want %q in it", got, want)
				}
			}
			for _, reject := range tt.reject {
				if strings.Contains(got, reject) {
					t.Errorf("got %q; want no %q in it", got, reject)
				}
			}
		})
	}
}

func TestRedditFeedRequestsKeepToTheRateLimit(t *testing.T) {
	listing := readTestdata(t, "reddit-listing.rss")

	// reset is the x-ratelimit-reset header of a response, and an empty one is left out.
	type response struct {
		status int
		reset  string
	}
	// Each request gets the next response, and any request after those the last one.
	tests := []struct {
		name         string
		pages        int
		responses    []response
		wantTimes    []time.Duration
		wantFailures int
	}{
		{
			"Pages fetched at once wait for each other", 3,
			[]response{{429, "12.3"}, {200, "3"}, {200, ""}, {200, ""}},
			[]time.Duration{0, 13 * time.Second, 16 * time.Second, 76 * time.Second}, 0,
		},
		{
			"A reset of 0 seconds means a full wait after a 429 and none after a success", 2,
			[]response{{429, "0"}, {200, "0"}},
			[]time.Duration{0, time.Minute, time.Minute}, 0,
		},
		{
			"The third refusal is the last", 1,
			[]response{{429, "1"}},
			[]time.Duration{0, time.Second, 2 * time.Second}, 1,
		},
		{
			"Waits of more than five minutes together are given up", 1,
			[]response{{429, "151"}, {429, "150"}},
			[]time.Duration{0, 151 * time.Second}, 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				startFreshReddit(t, "", "")
				start := time.Now()
				var mu sync.Mutex
				var times []time.Duration
				f := redditFetcher(t, func(*http.Request) (*http.Response, error) {
					mu.Lock()
					defer mu.Unlock()
					next := tt.responses[min(len(times), len(tt.responses)-1)]
					times = append(times, time.Since(start))
					header := http.Header{}
					if next.reset != "" {
						header.Set("x-ratelimit-reset", next.reset)
					}
					return &http.Response{StatusCode: next.status, Header: header, Body: io.NopCloser(strings.NewReader(listing))}, nil
				})

				got := fetchPages(context.Background(), f, slices.Repeat([]string{"https://www.reddit.com/r/golang/"}, tt.pages))
				if !slices.Equal(times, tt.wantTimes) {
					t.Errorf("requests were sent after %v; want %v", times, tt.wantTimes)
				}
				if failures := strings.Count(got, "# Error fetching"); failures != tt.wantFailures {
					t.Errorf("%d pages failed; want %d", failures, tt.wantFailures)
				}
			})
		})
	}
}
