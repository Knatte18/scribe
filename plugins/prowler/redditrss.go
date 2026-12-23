// redditrss.go reads Reddit from its public .rss feeds, which need no credentials.
// It keeps to the feeds' rate limit across the whole process.

package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// redditRSSHost is the host every feed is read from, whichever Reddit host a URL names.
const redditRSSHost = "www.reddit.com"

// redditRSSURL returns the address of the feed for the Reddit page at rawURL.
// rawURL must have a path, and may already be a feed's address.
// Its query and fragment are dropped.
func redditRSSURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse reddit URL %q: %w", rawURL, err)
	}
	if u.Path == "" {
		return "", fmt.Errorf("reddit URL %q has no path", rawURL)
	}

	u.Scheme = "https"
	u.Host = redditRSSHost
	u.RawQuery = ""
	u.Fragment = ""

	path := strings.TrimSuffix(u.Path, "/")
	path = strings.TrimSuffix(path, ".rss")
	path = strings.TrimSuffix(path, "/")
	u.Path = path + "/.rss"

	return u.String(), nil
}

// redditRSSBaseURL is what a link without a host in a feed's content is relative to.
var redditRSSBaseURL = &url.URL{Scheme: "https", Host: redditRSSHost}

// redditHTMLToMarkdown returns the text of an HTML fragment from a feed,
// with its links as markdown and its paragraphs and list items on lines of their own.
func redditHTMLToMarkdown(fragment string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + fragment + "</div>"))
	if err != nil {
		return htmlToText(fragment)
	}

	doc.Find("a").Each(func(_ int, anchor *goquery.Selection) {
		anchor.ReplaceWithHtml(html.EscapeString(redditAnchorToMarkdown(anchor)))
	})

	doc.Find("br").Each(func(_ int, lineBreak *goquery.Selection) {
		lineBreak.ReplaceWithHtml("\n\n")
	})
	doc.Find("p, blockquote").Each(func(_ int, block *goquery.Selection) {
		block.AppendHtml("\n\n")
	})
	doc.Find("li").Each(func(_ int, item *goquery.Selection) {
		item.PrependHtml("- ")
		item.AppendHtml("\n")
	})

	rewritten, err := doc.Find("div").First().Html()
	if err != nil {
		return htmlToText(fragment)
	}
	return htmlToText(rewritten)
}

// redditAnchorToMarkdown returns anchor as a markdown link with a complete address.
// The result is the bare address when that is also the anchor's text, and the bare text when it has no address.
func redditAnchorToMarkdown(anchor *goquery.Selection) string {
	text := strings.TrimSpace(anchor.Text())
	href, _ := anchor.Attr("href")
	if href == "" {
		return text
	}

	resolved := redditResolveHref(href)
	if text == resolved {
		return resolved
	}
	return "[" + text + "](" + resolved + ")"
}

// redditResolveHref returns href as a complete address, or unchanged when it cannot be parsed.
func redditResolveHref(href string) string {
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	return redditRSSBaseURL.ResolveReference(u).String()
}

// redditAtomCategory is an Atom category element.
type redditAtomCategory struct {
	// Term is the subreddit's name.
	Term string `xml:"term,attr"`
}

// redditAtomAuthor is an Atom author element.
type redditAtomAuthor struct {
	// Name has a "/u/" prefix.
	Name string `xml:"name"`
}

// redditAtomLink is an Atom link element.
type redditAtomLink struct {
	Href string `xml:"href,attr"`
}

// redditAtomFeed is a Reddit feed, with its entries in document order.
type redditAtomFeed struct {
	Title    string             `xml:"title"`
	Category redditAtomCategory `xml:"category"`
	Entries  []redditAtomEntry  `xml:"entry"`
}

// redditAtomEntry is one post or comment in a feed.
type redditAtomEntry struct {
	Title string `xml:"title"`
	// ID starts with "t3_" for a post and "t1_" for a comment.
	ID     string           `xml:"id"`
	Author redditAtomAuthor `xml:"author"`
	// Content is HTML.
	Content string         `xml:"content"`
	Link    redditAtomLink `xml:"link"`
}

// parseRedditFeed returns the feed in body, an Atom document.
func parseRedditFeed(body []byte) (redditAtomFeed, error) {
	var feed redditAtomFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return redditAtomFeed{}, fmt.Errorf("decode reddit atom feed: %w", err)
	}
	return feed, nil
}

// redditRSSAuthor returns an Atom author's name without its "/u/" or "u/" prefix.
func redditRSSAuthor(name string) string {
	name = strings.TrimPrefix(name, "/u/")
	name = strings.TrimPrefix(name, "u/")
	return name
}

// The comments Reddit puts around an author's own text in an entry's content.
const (
	redditRSSBodyStartMarker = "<!-- SC_OFF -->"
	redditRSSBodyEndMarker   = "<!-- SC_ON -->"
)

// redditRSSBody returns the author's own text in an entry's content as markdown, empty for a link post.
func redditRSSBody(content string) string {
	// Reddit leaves the markers out for a link post, whose content is only a thumbnail and a "submitted by" line.
	start := strings.Index(content, redditRSSBodyStartMarker)
	if start == -1 {
		return ""
	}
	start += len(redditRSSBodyStartMarker)

	end := strings.Index(content[start:], redditRSSBodyEndMarker)
	if end == -1 {
		return ""
	}

	return redditHTMLToMarkdown(content[start : start+end])
}

// redditRSSLinkURL returns the address a link post points to, taken from its entry's content.
// It is empty when the post points only to its own page, permalink.
func redditRSSLinkURL(content, permalink string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + content + "</div>"))
	if err != nil {
		return ""
	}

	var href string
	doc.Find("a").EachWithBreak(func(_ int, anchor *goquery.Selection) bool {
		if strings.TrimSpace(anchor.Text()) != "[link]" {
			return true
		}
		href, _ = anchor.Attr("href")
		return false
	})

	if href == permalink {
		return ""
	}
	return href
}

// redditPostFromFeed returns the thread in feed, the feed of the thread at sourceURL.
// The first entry must be the post.
// Comments without text are left out.
func redditPostFromFeed(feed redditAtomFeed, sourceURL string) (redditPost, error) {
	if len(feed.Entries) == 0 {
		return redditPost{}, fmt.Errorf("reddit atom feed %q has no entries", sourceURL)
	}

	first := feed.Entries[0]
	if !strings.HasPrefix(first.ID, "t3_") {
		return redditPost{}, fmt.Errorf("reddit atom feed %q: first entry id %q is not a post (t3_)", sourceURL, first.ID)
	}

	post := redditPost{
		Title:     first.Title,
		Subreddit: feed.Category.Term,
		Author:    redditRSSAuthor(first.Author.Name),
		Selftext:  redditRSSBody(first.Content),
		URL:       redditRSSLinkURL(first.Content, first.Link.Href),
		Flat:      true,
	}

	for _, entry := range feed.Entries[1:] {
		if !strings.HasPrefix(entry.ID, "t1_") {
			continue
		}
		body := redditRSSBody(entry.Content)
		if body == "" {
			continue
		}
		post.Comments = append(post.Comments, redditComment{
			Author: redditRSSAuthor(entry.Author.Name),
			Body:   body,
		})
	}

	return post, nil
}

// formatRedditListing returns feed, such as a subreddit's or a user's, as a markdown list with one line per entry.
// sourceURL is the page the reader asked for.
func formatRedditListing(feed redditAtomFeed, sourceURL string) string {
	var markdown strings.Builder
	fmt.Fprintf(&markdown, "# %s\n\n", feed.Title)
	fmt.Fprintf(&markdown, "Source: %s\n\n", sourceURL)

	for _, entry := range feed.Entries {
		fmt.Fprintf(&markdown, "- %s by u/%s: %s\n", entry.Title, redditRSSAuthor(entry.Author.Name), entry.Link.Href)
	}

	return strings.TrimRight(markdown.String(), "\n")
}

// Limits for reading feeds.
// Reddit allows about one request per 60 seconds from one IP address,
// and says in the x-ratelimit-reset header of every response how many seconds are left.
const (
	// redditRSSMinSpacing is the wait between requests when a response does not say how long to wait.
	// It is no lower bound on what a response does say.
	redditRSSMinSpacing = 60 * time.Second
	// redditRSSMaxWait bounds all the waiting for one feed together, retries included.
	redditRSSMaxWait = 5 * time.Minute
	// redditRSSLogWaitThreshold is the longest wait that is not logged.
	redditRSSLogWaitThreshold = 2 * time.Second
	// redditRSSMaxAttempts is the most requests sent for one feed.
	redditRSSMaxAttempts = 3
)

// redditRSSWait blocks for wait, or returns the context's error when ctx ends first.
// It is a variable so that the wait can be replaced.
var redditRSSWait = func(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// redditRSSLogOut is where long waits are logged.
// It must not be stdout, which carries only the program's result.
var redditRSSLogOut io.Writer = os.Stderr

// redditRSSLimiter spaces out feed requests so that they keep to Reddit's rate limit.
// One caller at a time holds its token, and only the holder may pace and record.
type redditRSSLimiter struct {
	// token holds one value while no caller has the token.
	// It is a channel because a wait for a mutex cannot be cancelled or time out.
	token chan struct{}
	// nextAllowed is the earliest time for the next request, and belongs to the token's holder.
	nextAllowed time.Time
}

// newRedditRSSLimiter returns a limiter that lets the first request through at once.
func newRedditRSSLimiter() *redditRSSLimiter {
	limiter := &redditRSSLimiter{token: make(chan struct{}, 1)}
	limiter.token <- struct{}{}
	return limiter
}

// redditRSSLimit is the limiter of the whole process, since Reddit counts requests per IP address.
var redditRSSLimit = newRedditRSSLimiter()

// reset returns the limiter to its initial state.
// No fetch may be under way.
func (l *redditRSSLimiter) reset() {
	select {
	case <-l.token:
	default:
	}
	l.token <- struct{}{}
	l.nextAllowed = time.Time{}
}

// acquire waits for the token until ctx ends or deadline passes.
// A caller that gets it must release it.
func (l *redditRSSLimiter) acquire(ctx context.Context, deadline time.Time) error {
	// A select with several cases ready picks one at random,
	// so the one below could hand the token to a cancelled caller.
	if err := ctx.Err(); err != nil {
		return err
	}

	wait := deadline.Sub(timeNow())
	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-l.token:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return fmt.Errorf("reddit rss rate limiter: waited %s for the request slot", wait)
	}
}

// release gives the token back.
// The caller must hold it.
func (l *redditRSSLimiter) release() {
	l.token <- struct{}{}
}

// pace waits until the next request is allowed, and logs a long wait with rawURL as the page it is for.
// It does not wait at all when that time is past deadline.
func (l *redditRSSLimiter) pace(ctx context.Context, deadline time.Time, rawURL string) error {
	wait := l.nextAllowed.Sub(timeNow())
	if wait <= 0 {
		return nil
	}
	if timeNow().Add(wait).After(deadline) {
		return fmt.Errorf("reddit rss rate limiter: pacing wait of %s for %s would cross deadline %s", wait, rawURL, deadline.Format(time.RFC3339))
	}

	if wait > redditRSSLogWaitThreshold {
		fmt.Fprintf(redditRSSLogOut, "prowler: reddit rss rate limit, waiting %s before fetching %s\n", wait, rawURL)
	}
	return redditRSSWait(ctx, wait)
}

// record sets when the next request is allowed, from the headers of the response just received.
func (l *redditRSSLimiter) record(headers http.Header) {
	l.nextAllowed = timeNow().Add(redditRSSResetDelay(headers))
}

// redditRSSResetDelay returns how long a response's headers say to wait before the next request, in whole seconds.
// It is the default spacing when they do not say.
func redditRSSResetDelay(headers http.Header) time.Duration {
	// Reddit writes its other rate limit headers with decimals, such as "0.0".
	seconds, err := strconv.ParseFloat(headers.Get("x-ratelimit-reset"), 64)
	if err != nil || seconds < 0 {
		return redditRSSMinSpacing
	}
	return time.Duration(math.Ceil(seconds)) * time.Second
}

// fetchRedditRSSFeed returns the feed for the Reddit page at rawURL, with at least one entry.
// It may wait several minutes for Reddit's rate limit.
func fetchRedditRSSFeed(ctx context.Context, f fetcher, rawURL string) (redditAtomFeed, error) {
	deadline := timeNow().Add(redditRSSMaxWait)

	feedURL, err := redditRSSURL(rawURL)
	if err != nil {
		return redditAtomFeed{}, fmt.Errorf("build reddit rss URL: %w", err)
	}

	// The token is kept through the retries:
	// another fetch let in between would spend the window this one waits for.
	if err := redditRSSLimit.acquire(ctx, deadline); err != nil {
		return redditAtomFeed{}, err
	}
	defer redditRSSLimit.release()

	for attempt := 1; ; attempt++ {
		if err := redditRSSLimit.pace(ctx, deadline, rawURL); err != nil {
			return redditAtomFeed{}, err
		}

		resp, body, err := requestRedditRSS(ctx, f, feedURL)
		if err != nil {
			return redditAtomFeed{}, err
		}
		redditRSSLimit.record(resp.Header)

		// Reddit's 429 has an empty body, so only the status shows it.
		if resp.StatusCode != http.StatusTooManyRequests {
			return redditFeedFromResponse(resp.StatusCode, body, rawURL)
		}
		if attempt == redditRSSMaxAttempts {
			resetSeconds := redditRSSResetDelay(resp.Header).Seconds()
			return redditAtomFeed{}, fmt.Errorf("reddit rss request returned status 429, reset in %.0fs", resetSeconds)
		}
	}
}

// requestRedditRSS returns Reddit's response for feedURL, whatever its status, and the body read from it.
func requestRedditRSS(ctx context.Context, f fetcher, feedURL string) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("build reddit rss request: %w", err)
	}
	req.Header.Set("User-Agent", redditAPIUserAgent())
	req.Header.Set("Accept", "application/atom+xml")

	resp, err := f.do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("reddit rss request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read reddit rss response: %w", err)
	}
	return resp, body, nil
}

// redditFeedFromResponse returns the feed in body, Reddit's answer for rawURL with HTTP status statusCode.
// The feed has at least one entry.
func redditFeedFromResponse(statusCode int, body []byte, rawURL string) (redditAtomFeed, error) {
	if statusCode < 200 || statusCode >= 300 {
		if reason, blocked := looksLikeBlockPage(string(body)); blocked {
			return redditAtomFeed{}, fmt.Errorf("reddit rss response looked like a wall (%s)", reason)
		}
		return redditAtomFeed{}, fmt.Errorf("reddit rss request returned status %d", statusCode)
	}

	feed, err := parseRedditFeed(body)
	if err != nil {
		// Reddit may serve a wall as an HTML page with status 200.
		if reason, blocked := looksLikeBlockPage(string(body)); blocked {
			return redditAtomFeed{}, fmt.Errorf("reddit rss response looked like a wall (%s) rather than a feed", reason)
		}
		return redditAtomFeed{}, err
	}
	// Reddit answers a page that does not exist with status 404 and a valid feed without entries,
	// so an empty feed is a failed read at any status.
	if len(feed.Entries) == 0 {
		return redditAtomFeed{}, fmt.Errorf("reddit rss feed %q has no entries", rawURL)
	}
	return feed, nil
}

// fetchRedditRSS returns the Reddit page at rawURL as markdown, read from its feed.
// The address of a thread gives the post with its comments, and any other address a list of entries.
func fetchRedditRSS(ctx context.Context, f fetcher, rawURL string) (string, error) {
	feed, err := fetchRedditRSSFeed(ctx, f, rawURL)
	if err != nil {
		return "", err
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse reddit URL %q: %w", rawURL, err)
	}

	if strings.Contains(u.Path, "/comments/") {
		post, err := redditPostFromFeed(feed, rawURL)
		if err != nil {
			return "", err
		}
		return formatRedditThread(post, rawURL), nil
	}

	return formatRedditListing(feed, rawURL), nil
}
