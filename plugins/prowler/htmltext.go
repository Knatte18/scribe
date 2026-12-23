// htmltext.go converts HTML, a fragment or a whole document, into plain text with tidy whitespace.

package main

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Runs of whitespace that HTML leaves behind in its text.
var (
	horizontalWhitespaceRun = regexp.MustCompile(`[ \t]+`)
	leadingLineWhitespace   = regexp.MustCompile(`\n[ \t]+`)
	excessBlankLines        = regexp.MustCompile(`\n{3,}`)
)

// htmlToText returns the visible text of an HTML fragment.
// Link targets are lost, and so is the break between two blocks that have no whitespace between them.
func htmlToText(fragment string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + fragment + "</div>"))
	if err != nil {
		return ""
	}
	doc.Find("script, style, noscript").Remove()

	text := doc.Find("div").First().Text()
	return normalizeWhitespace(text)
}

// stripToBodyText returns the visible text of an HTML document's body, without its navigation, header and footer.
func stripToBodyText(fullHTML string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(fullHTML))
	if err != nil {
		return ""
	}
	doc.Find("script, style, noscript, nav, header, footer").Remove()

	body := doc.Find("body")
	if body.Length() == 0 {
		return ""
	}

	bodyHTML, err := body.Html()
	if err != nil {
		return ""
	}
	return htmlToText(bodyHTML)
}

// normalizeWhitespace returns text with single spaces, unindented lines, at most one blank line in a row,
// and no whitespace at either end.
func normalizeWhitespace(text string) string {
	text = horizontalWhitespaceRun.ReplaceAllString(text, " ")
	text = leadingLineWhitespace.ReplaceAllString(text, "\n")
	text = excessBlankLines.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(text)
}
