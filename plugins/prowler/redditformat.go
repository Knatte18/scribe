// redditformat.go defines a Reddit thread independent of where it was read, and renders it as markdown.
// It also builds such a thread from the OAuth API's listings.

package main

import (
	"fmt"
	"strings"
)

// redditPost is one Reddit thread: a post and its comments.
type redditPost struct {
	Title string
	// Subreddit has no "r/" prefix.
	Subreddit string
	// Author has no "u/" prefix.
	Author string
	// Score is nil when the source does not report scores.
	Score *int
	// Selftext is the post's own text, empty for a link post.
	Selftext string
	// URL is where a link post points.
	URL string
	// Flat means the source does not tell which comment a comment replies to.
	// Comments then holds replies too, and none of them has Replies.
	Flat     bool
	Comments []redditComment
}

// redditComment is one Reddit comment with its direct replies.
type redditComment struct {
	// Author has no "u/" prefix.
	Author string
	// Score is nil when the source does not report scores.
	Score *int
	Body  string
	// Replies have no Replies of their own.
	Replies []redditComment
}

// formatRedditThread returns post as markdown, with sourceURL as the page it came from.
// It shows comments and the replies under each up to the display limit, and copies their text unchanged.
func formatRedditThread(post redditPost, sourceURL string) string {
	var markdown strings.Builder
	fmt.Fprintf(&markdown, "# %s\n\n", post.Title)

	if post.Score != nil {
		fmt.Fprintf(&markdown, "Reddit | r/%s | %d points | by u/%s\n\n", post.Subreddit, *post.Score, post.Author)
	} else {
		fmt.Fprintf(&markdown, "Reddit | r/%s | by u/%s\n\n", post.Subreddit, post.Author)
	}
	fmt.Fprintf(&markdown, "Source: %s\n\n", sourceURL)

	if post.Selftext != "" {
		markdown.WriteString(post.Selftext)
		markdown.WriteString("\n\n")
	} else if post.URL != "" {
		fmt.Fprintf(&markdown, "Link: %s\n\n", post.URL)
	}

	if len(post.Comments) > 0 {
		if post.Flat {
			markdown.WriteString("## Comments\n\n")
		} else {
			markdown.WriteString("## Top Comments\n\n")
		}

		comments := post.Comments
		if len(comments) > maxTopComments {
			comments = comments[:maxTopComments]
		}
		for _, comment := range comments {
			writeRedditComment(&markdown, comment)
		}
	}

	return strings.TrimRight(markdown.String(), "\n")
}

// writeRedditComment adds comment to markdown, followed by its replies as blockquotes up to the display limit.
func writeRedditComment(markdown *strings.Builder, comment redditComment) {
	if comment.Score != nil {
		fmt.Fprintf(markdown, "**u/%s** (%d points):\n%s\n\n", comment.Author, *comment.Score, comment.Body)
	} else {
		fmt.Fprintf(markdown, "**u/%s**:\n%s\n\n", comment.Author, comment.Body)
	}

	replies := comment.Replies
	if len(replies) > maxTopComments {
		replies = replies[:maxTopComments]
	}
	for _, reply := range replies {
		fmt.Fprintf(markdown, "> **u/%s**: %s\n", reply.Author, reply.Body)
	}
	if len(replies) > 0 {
		markdown.WriteString("\n")
	}
}

// redditPostFromListings returns the thread in listings, with every comment and its direct replies.
// listings is the OAuth API's answer for a thread: a listing that holds the post, then one that holds the comments.
func redditPostFromListings(listings []redditListing) (redditPost, error) {
	if len(listings) == 0 {
		return redditPost{}, fmt.Errorf("reddit thread response had no listings")
	}

	var thing redditThing
	var foundPost bool
	for _, child := range listings[0].Data.Children {
		if child.Kind == "t3" {
			thing = child.Data
			foundPost = true
			break
		}
	}
	if !foundPost {
		return redditPost{}, fmt.Errorf("reddit thread response's first listing had no post (t3) child")
	}

	post := redditPost{
		Title:     thing.Title,
		Subreddit: thing.Subreddit,
		Author:    thing.Author,
		Score:     &thing.Score,
		Selftext:  thing.Selftext,
		URL:       thing.URL,
	}

	if len(listings) > 1 {
		for _, child := range listings[1].Data.Children {
			if child.Kind == "t1" {
				post.Comments = append(post.Comments, redditCommentFromChild(child))
			}
		}
	}

	return post, nil
}

// redditCommentFromChild returns the comment in child, which must be of kind "t1", with its direct replies.
func redditCommentFromChild(child redditChild) redditComment {
	comment := redditComment{
		Author: child.Data.Author,
		Score:  &child.Data.Score,
		Body:   child.Data.Body,
	}

	for _, reply := range redditReplies(child.Data.Replies) {
		if reply.Kind != "t1" {
			continue
		}
		comment.Replies = append(comment.Replies, redditComment{
			Author: reply.Data.Author,
			Score:  &reply.Data.Score,
			Body:   reply.Data.Body,
		})
	}

	return comment
}
