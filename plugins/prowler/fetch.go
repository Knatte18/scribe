// fetch.go turns one URL into readable markdown.
// It tries the cheapest source first and a headless browser last.

package main

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	nurl "net/url"
	"regexp"

	"github.com/andybalholm/brotli"
	readability "github.com/go-shiori/go-readability"
)

// errUnsupportedContentEncoding means a response body is compressed in a way this program cannot decode.
var errUnsupportedContentEncoding = errors.New("unsupported Content-Encoding")

// minUsableTextLength is the length in bytes below which extracted text is more likely
// a menu or a cookie notice than an article.
const minUsableTextLength = 100

// noReadableContent is the text shown for a page that was fetched but holds nothing readable.
const noReadableContent = "Could not extract readable content from this page."

// scriptStyleNoscriptBlock matches <script>, <style> and <noscript> elements with their contents.
var scriptStyleNoscriptBlock = regexp.MustCompile(`(?is)<(script|style|noscript)\b[^>]*>.*?</(script|style|noscript)>`)

// errorResult returns the markdown shown for a url that could not be fetched, with detail as the reason.
func errorResult(url, detail string) string {
	return "# Error fetching " + url + "\n\n" + detail
}

// articleResult returns the markdown for an article found at url.
func articleResult(url, title, text string) string {
	return "# " + title + "\n\nSource: " + url + "\n\n" + text
}

// untitledResult returns the markdown for text from a page without a known title.
func untitledResult(url, text string) string {
	return "# " + url + "\n\n" + text
}

// fetchPage returns the readable content of url as markdown, or markdown that says why there is none.
func fetchPage(ctx context.Context, f fetcher, url string) string {
	if out, handled := fetchWithAdapter(ctx, f, url); handled {
		return out
	}

	rawHTML, pageURL, err := requestPage(ctx, f, url)
	if errors.Is(err, errUnsupportedContentEncoding) {
		return renderOrElse(ctx, f, url, untitledResult(url, noReadableContent))
	}
	if err != nil {
		return errorResult(url, err.Error())
	}

	// A real browser can clear some of the challenges that stop a plain request.
	if reason, blocked := looksLikeBlockPage(string(rawHTML)); blocked {
		return renderOrElse(ctx, f, url, errorResult(url, "blocked: "+reason))
	}

	return extractPage(ctx, f, url, rawHTML, pageURL)
}

// fetchWithAdapter returns the answer of the first site adapter that matches url.
// handled is false when no adapter matches, or when the one that does has no answer.
func fetchWithAdapter(ctx context.Context, f fetcher, url string) (out string, handled bool) {
	for _, adapter := range f.adapters {
		if adapter.Matches(url) {
			return adapter.Fetch(ctx, f, url)
		}
	}
	return "", false
}

// requestPage returns the decompressed body of url, and url in its parsed form.
func requestPage(ctx context.Context, f fetcher, url string) (body []byte, pageURL *nurl.URL, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}
	for key, values := range defaultHeaders() {
		req.Header[key] = values
	}

	resp, err := f.do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	compressedBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	// net/http decompresses a body on its own only when the request does not set Accept-Encoding.
	body, err = decodeContentEncoding(compressedBody, resp.Header.Get("Content-Encoding"))
	if err != nil {
		return nil, nil, err
	}
	return body, req.URL, nil
}

// extractPage returns the readable content of rawHTML, the page at url, as markdown.
// When rawHTML holds too little text, the content comes from the page as a browser renders it.
func extractPage(ctx context.Context, f fetcher, url string, rawHTML []byte, pageURL *nurl.URL) string {
	cleaned := scriptStyleNoscriptBlock.ReplaceAll(rawHTML, nil)

	// go-readability returns no error when it finds no text at all, such as on a page that hides its content.
	article, err := readability.FromReader(bytes.NewReader(cleaned), pageURL)
	if err == nil && article.TextContent != "" {
		result := articleResult(url, article.Title, article.TextContent)
		if len(article.TextContent) >= minUsableTextLength {
			return result
		}
		return renderOrElse(ctx, f, url, result)
	}

	if bodyText := stripToBodyText(string(rawHTML)); len(bodyText) > minUsableTextLength {
		return untitledResult(url, bodyText)
	}

	return renderOrElse(ctx, f, url, untitledResult(url, noReadableContent))
}

// renderOrElse returns the content of url as a browser renders it,
// or alternative when the browser gets no content or meets a bot wall.
func renderOrElse(ctx context.Context, f fetcher, url, alternative string) string {
	text, ok := f.browser(ctx, url)
	if !ok || text == "" {
		return alternative
	}
	if _, blocked := looksLikeBlockPage(text); blocked {
		return alternative
	}
	return text
}

// decodeContentEncoding returns body decompressed.
// contentEncoding is the value of the response's Content-Encoding header, empty when it has none.
func decodeContentEncoding(body []byte, contentEncoding string) ([]byte, error) {
	switch contentEncoding {
	case "", "identity":
		return body, nil
	case "gzip":
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		defer reader.Close()
		return io.ReadAll(reader)
	case "deflate":
		reader := flate.NewReader(bytes.NewReader(body))
		defer reader.Close()
		return io.ReadAll(reader)
	case "br":
		return io.ReadAll(brotli.NewReader(bytes.NewReader(body)))
	default:
		return nil, errUnsupportedContentEncoding
	}
}
