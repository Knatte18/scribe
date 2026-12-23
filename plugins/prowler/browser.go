// browser.go fetches pages through headless Chrome, for content that exists only after client-side JavaScript has run.

package main

import (
	"context"
	"fmt"
	nurl "net/url"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	readability "github.com/go-shiori/go-readability"
)

// Time limits for one page rendered in headless Chrome.
const (
	// browserOverallTimeout is an outer limit on one render; the shorter limit below ends a slow render first.
	browserOverallTimeout = 60 * time.Second
	// browserNavigationTimeout covers Chrome's startup, the navigation, the settle delay and reading the HTML.
	browserNavigationTimeout = 30 * time.Second
	// renderSettleDelay is the time a loaded page gets to render its dynamic content.
	renderSettleDelay = 2 * time.Second
)

// fetchWithBrowser returns the readable content of url as markdown, after its JavaScript has run.
// ok is false when there is no usable content, also when no Chrome is installed.
func fetchWithBrowser(ctx context.Context, url string) (out string, ok bool) {
	chromePath := findChromeExecutable()
	if chromePath == "" {
		fmt.Fprintln(os.Stderr, "prowler: Chrome not found, skipping browser fallback")
		return "", false
	}
	fmt.Fprintln(os.Stderr, "prowler: falling back to headless Chrome for "+url)

	renderedHTML, err := renderInChrome(ctx, chromePath, url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prowler: headless Chrome fetch failed for "+url+": "+err.Error())
		return "", false
	}

	// Without a parsed URL, relative links stay relative and the text is the same.
	parsedURL, _ := nurl.Parse(url)
	article, err := readability.FromReader(strings.NewReader(renderedHTML), parsedURL)
	if err == nil && article.TextContent != "" {
		return articleResult(url, article.Title, article.TextContent), true
	}

	if bodyText := stripToBodyText(renderedHTML); len(bodyText) > minUsableTextLength {
		return untitledResult(url, bodyText), true
	}

	return "", false
}

// renderInChrome returns the HTML of url as the Chrome executable at chromePath renders it.
func renderInChrome(ctx context.Context, chromePath, url string) (string, error) {
	allocatorOptions := append(
		append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...),
		chromedp.ExecPath(chromePath),
		chromedp.Flag("headless", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
	)

	overallCtx, overallCancel := context.WithTimeout(ctx, browserOverallTimeout)
	defer overallCancel()

	allocatorCtx, allocatorCancel := chromedp.NewExecAllocator(overallCtx, allocatorOptions...)
	defer allocatorCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocatorCtx)
	defer browserCancel()

	navigationCtx, navigationCancel := context.WithTimeout(browserCtx, browserNavigationTimeout)
	defer navigationCancel()

	var renderedHTML string
	err := chromedp.Run(navigationCtx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Navigate returns at the browser's load event, before client-side JavaScript has rendered,
		// and chromedp has no wait for an idle network.
		chromedp.Sleep(renderSettleDelay),
		chromedp.OuterHTML("html", &renderedHTML, chromedp.ByQuery),
	)
	return renderedHTML, err
}
