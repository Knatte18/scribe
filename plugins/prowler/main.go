// Package main is a command that fetches web pages, also those a plain request cannot read, as markdown.
// It takes one or more URLs, writes all the results to one file under .scratch in the working directory,
// and prints the path of that file as its only line on stdout.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
)

// resultJoiner separates the pages in the output file.
const resultJoiner = "\n\n---\n\n"

// newFetcher returns a fetcher that uses the real network, a local Chrome and every site adapter.
func newFetcher() fetcher {
	return fetcher{
		do:       httpClient.Do,
		browser:  fetchWithBrowser,
		adapters: defaultAdapters(),
	}
}

// fetchPages returns the content of every URL as one markdown text, in the order of urls.
// A page that could not be fetched has the reason in its place.
func fetchPages(ctx context.Context, f fetcher, urls []string) string {
	results := make([]string, len(urls))

	done := make(chan struct{})
	for i, url := range urls {
		go func() {
			results[i] = fetchPage(ctx, f, url)
			done <- struct{}{}
		}()
	}
	for range urls {
		<-done
	}

	return strings.Join(results, resultJoiner)
}

// main fetches the URLs given as arguments and prints the path of the file that holds their content.
func main() {
	urls := os.Args[1:]
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: prowler <url> [url2] [url3]...")
		os.Exit(1)
	}

	content := fetchPages(context.Background(), newFetcher(), urls)

	path, err := writeOutput(urls[0], content)
	if err != nil {
		fmt.Fprintln(os.Stderr, "prowler: failed to write output file: "+err.Error())
		os.Exit(1)
	}

	fmt.Println(path)
}
