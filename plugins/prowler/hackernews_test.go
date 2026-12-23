// hackernews_test.go tests how Hacker News pages become markdown, with canned answers from the Algolia API.

package main

import (
	"context"
	"testing"
)

func TestHackerNewsDiscussionsComeFromTheAPIAndOtherPagesFromTheSite(t *testing.T) {
	t.Parallel()
	const itemURL = "https://news.ycombinator.com/item?id=1"
	const apiURL = "https://hn.algolia.com/api/v1/items/1"

	tests := []struct {
		name    string
		url     string
		answers map[string]answer
		want    string
	}{
		{
			"Link with comments", itemURL,
			map[string]answer{apiURL: {200, `{"title": "A Cool Project", "points": 250, "author": "pg", "url": "https://example.com/cool",
				"children": [{"author": "alice", "text": "<p>This is <b>alice's</b> comment.</p>"}, {"author": "bob", "text": "Plain text."}]}`}},
			"# A Cool Project\n\nHN | 250 points | by pg\n\nLink: https://example.com/cool\n\n" +
				"## Top Comments\n\n**alice**:\nThis is alice's comment.\n\n**bob**:\nPlain text.",
		},
		{
			"Question", itemURL,
			map[string]answer{apiURL: {200, `{"title": "Ask HN: Why?", "points": 5, "author": "carol", "text": "<p>The question.</p>"}`}},
			"# Ask HN: Why?\n\nHN | 5 points | by carol\n\nThe question.",
		},
		{
			"Deleted item", itemURL,
			map[string]answer{apiURL: {200, `{"title": null, "text": null}`}, itemURL: {200, riverPage}},
			"# Glomma\n\nSource: " + itemURL + "\n\n" + riverText,
		},
		{
			"API out of order", itemURL,
			map[string]answer{apiURL: {500, `{"title": "Internal error"}`}, itemURL: {200, riverPage}},
			"# Glomma\n\nSource: " + itemURL + "\n\n" + riverText,
		},
		{
			"Page that is no discussion", "https://news.ycombinator.com/newest",
			map[string]answer{"https://news.ycombinator.com/newest": {200, riverPage}},
			"# Glomma\n\nSource: https://news.ycombinator.com/newest\n\n" + riverText,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := fetcher{
				do:       answerFrom(tt.answers),
				browser:  func(context.Context, string) (string, bool) { return "", false },
				adapters: defaultAdapters(),
			}
			if got := fetchPage(context.Background(), f, tt.url); got != tt.want {
				t.Errorf("got %q; want %q", got, tt.want)
			}
		})
	}
}
