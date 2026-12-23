// headers.go holds the HTTP client and the headers that make a plain page request look like a browser's.

package main

import (
	"net/http"
	"time"
)

// browserUserAgent is the User-Agent of a desktop Chrome.
const browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

// defaultHeaders returns the headers a desktop browser sends with a page request.
// They ask for a compressed response, which the receiver must decompress itself.
func defaultHeaders() http.Header {
	headers := http.Header{}
	headers.Set("User-Agent", browserUserAgent)
	headers.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	headers.Set("Accept-Language", "en-US,en;q=0.9,nb;q=0.8")
	headers.Set("Accept-Encoding", "gzip, deflate, br")
	headers.Set("Cache-Control", "no-cache")
	headers.Set("DNT", "1")
	return headers
}

// httpClient sends every request made without a browser, and follows redirects.
var httpClient = &http.Client{
	Timeout: 60 * time.Second,
}
