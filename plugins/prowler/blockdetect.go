// blockdetect.go recognizes bot walls and challenge pages.
// Such a page is long enough to pass for an article, so its length alone does not give it away.

package main

import "strings"

// blockSignature is one recognizable marker of a bot wall or challenge page.
type blockSignature struct {
	// name is the reason shown to the user.
	name string
	// marker is lowercase text that such a page contains.
	marker string
}

// blockSignatures holds the known markers, each unlikely to appear in a genuine article or forum post.
var blockSignatures = []blockSignature{
	{name: "network-security block", marker: "blocked by network security"},
	{name: "bot challenge", marker: "prove your humanity"},
	{name: "bot challenge", marker: "complete the challenge below"},
	{name: "bot challenge", marker: "checking your browser before accessing"},
	{name: "bot challenge", marker: "verifying you are human"},
	{name: "bot challenge", marker: "enable javascript and cookies to continue"},
	{name: "bot challenge", marker: "attention required! | cloudflare"},
	{name: "bot challenge", marker: "verifying your browser"},
	// Reddit's challenge page shows its text only after its JavaScript has run.
	// This hidden form field is in the HTML from the start.
	{name: "bot challenge", marker: `name="js_challenge"`},
}

// looksLikeBlockPage reports whether text, in any letter case, comes from a bot wall or challenge page.
// text may be HTML, plain text or a JSON body.
// reason names the kind of wall, and is empty when blocked is false.
func looksLikeBlockPage(text string) (reason string, blocked bool) {
	lowered := strings.ToLower(text)
	for _, signature := range blockSignatures {
		if strings.Contains(lowered, signature.marker) {
			return signature.name, true
		}
	}
	return "", false
}
