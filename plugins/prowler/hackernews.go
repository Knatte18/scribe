// hackernews.go implements the site adapter for Hacker News.
// It reads discussions as JSON from the Algolia API at https://hn.algolia.com/api.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// hackerNewsItemAPIBase is the address that an item id is appended to.
const hackerNewsItemAPIBase = "https://hn.algolia.com/api/v1/items/"

// hackerNewsItem is a story or a comment as the Algolia API returns it.
type hackerNewsItem struct {
	Title  string `json:"title"`
	Points int    `json:"points"`
	Author string `json:"author"`
	URL    string `json:"url"`
	// Text is HTML.
	Text     string           `json:"text"`
	Children []hackerNewsItem `json:"children"`
}

// hackerNewsAdapter is the site adapter for Hacker News discussions.
type hackerNewsAdapter struct{}

// Matches reports whether rawURL is a Hacker News item page, such as https://news.ycombinator.com/item?id=1.
func (hackerNewsAdapter) Matches(rawURL string) bool {
	_, ok := hackerNewsItemID(rawURL)
	return ok
}

// Fetch returns the discussion at rawURL as markdown.
// handled is false when the discussion could not be read or is empty.
func (hackerNewsAdapter) Fetch(ctx context.Context, f fetcher, rawURL string) (out string, handled bool) {
	id, ok := hackerNewsItemID(rawURL)
	if !ok {
		return "", false
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, hackerNewsItemAPIBase+id, nil)
	if err != nil {
		return "", false
	}

	resp, err := f.do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false
	}

	var item hackerNewsItem
	if err := json.Unmarshal(body, &item); err != nil {
		return "", false
	}

	// The API answers for a deleted item with an item that has neither.
	if item.Title == "" && item.Text == "" {
		return "", false
	}

	return formatHackerNewsItem(item), true
}

// hackerNewsItemID returns the item id in rawURL, and reports whether rawURL is a Hacker News item page.
func hackerNewsItemID(rawURL string) (id string, ok bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}
	if strings.TrimPrefix(parsed.Hostname(), "www.") != "news.ycombinator.com" {
		return "", false
	}
	if strings.Trim(parsed.Path, "/") != "item" {
		return "", false
	}

	id = parsed.Query().Get("id")
	// Algolia keys its items by Hacker News's own ids, which are numbers.
	if _, err := strconv.Atoi(id); err != nil {
		return "", false
	}
	return id, true
}

// formatHackerNewsItem returns item as markdown: its title, points and author, its text or link,
// and its top-level comments up to the display limit.
func formatHackerNewsItem(item hackerNewsItem) string {
	var markdown strings.Builder
	fmt.Fprintf(&markdown, "# %s\n\n", item.Title)
	fmt.Fprintf(&markdown, "HN | %d points | by %s\n\n", item.Points, item.Author)

	if item.Text != "" {
		markdown.WriteString(htmlToText(item.Text))
		markdown.WriteString("\n\n")
	} else {
		fmt.Fprintf(&markdown, "Link: %s\n\n", item.URL)
	}

	topComments := item.Children
	if len(topComments) > maxTopComments {
		topComments = topComments[:maxTopComments]
	}

	if len(topComments) > 0 {
		markdown.WriteString("## Top Comments\n\n")
		for _, comment := range topComments {
			fmt.Fprintf(&markdown, "**%s**:\n%s\n\n", comment.Author, htmlToText(comment.Text))
		}
	}

	return strings.TrimRight(markdown.String(), "\n")
}
