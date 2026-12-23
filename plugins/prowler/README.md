# prowler

prowler fetches pages that the built-in `WebFetch` tool cannot read, and returns them as markdown:
bot-blocked sites, paywalls, JS-rendered content and Reddit posts.
It also searches and reads GitHub repositories without cloning them.

## Install

1. `/plugin marketplace add Knatte18/scribe`
2. `/plugin install prowler@scribe`

The plugin's skills are then available in every Claude Code session.

It needs these programs on the machine:

- A Go toolchain on `PATH`, for the first fetch.
- Chrome or Chromium, for pages that need a real browser.
  prowler looks at the path in the `CHROME_PATH` environment variable first, and then in the usual install locations.
  Without a browser, it returns what it can read without one.
- An authenticated `gh`, for the GitHub scripts.

## Fetching pages

`scripts/run.sh <url> [<url>...]` writes the content of every page to one file and prints the file's path.

The repository holds no compiled binary.
The first run builds `bin/prowler` (`bin/prowler.exe` on Windows), which makes it slower than the later ones.
A build that was killed leaves a lock behind, and a later run removes it after five minutes.
To remove it yourself, run `rm -rf plugins/prowler/bin/.build.lock`.

prowler reads a page the cheapest way that works:

1. A site adapter, when one matches the URL.
2. A plain request, with the article extracted from the HTML.
3. Headless Chrome, when the plain request meets a bot wall or gives too little text.

### Hacker News

Discussion pages (`item?id=N`) are read from the Algolia JSON API.

### Reddit

Reddit works without any setup, through its public `.rss` feeds.
Reddit allows about one such request per 60 seconds from one IP address, so several Reddit URLs take minutes.

With credentials, prowler uses Reddit's OAuth API instead.
It gives scores, one level of replies and more comments, and allows 100 requests per minute.
Register a "script"-type app at `https://www.reddit.com/prefs/apps`, and set these environment variables:

- `PROWLER_REDDIT_CLIENT_ID` and `PROWLER_REDDIT_CLIENT_SECRET`: the app's credentials.

`PROWLER_REDDIT_USER_AGENT` is optional and replaces the User-Agent of the API and `.rss` requests,
with or without credentials.

Reddit reviews new apps by hand, and often rejects small personal projects.

When both ways fail, prowler reports why and does not try Chrome:
a browser request after a failed one can make Reddit block the IP address.

## GitHub scripts

Each script does its whole job in one call, so that an agent does not have to compose a series of `gh api` calls.
The header of each script gives its arguments, output and exit codes.

### `scripts/github-code-search.sh`

Runs one code search query across up to 10 repositories, the number of code searches GitHub allows per minute.
Some of its behavior follows from how GitHub's search works:

- It searches one repository at a time, and refuses a query that contains `repo:`:
  GitHub uses only the last such qualifier and drops the others silently.
- It checks that every repository exists before the first search:
  GitHub answers for one that does not exist as if it had no matches.
- It fails when GitHub marks a result as incomplete.
- It returns at most 100 matches per repository, and says on stderr when there are more.

### `scripts/github-tree.sh`

Lists the files of a repository or of one directory, or with `--children` only the directory's own entries.
It fails when the list passes 1000 entries, so that a very large repository does not flood the reader;
`--max-entries N` changes the limit.
When GitHub cuts off the list of a large repository, the script reads it one directory at a time instead.

### `scripts/github-read.sh`

Prints one file from the default branch.
It reads from `https://raw.githubusercontent.com/`, which is faster than the API,
and through `gh api` when that fails, as it does for a private repository.
Without `curl`, it goes straight to `gh api`.

## Tests

None of these contacts a site, but the first build downloads the Go modules.

- `go test -count=1 ./...` in this directory tests the fetcher, the GitHub scripts and,
  except on Windows, the repository's `update-plugins.sh`.
  It runs the real `bash`, `gh` and `curl` against a local server, and Chrome when there is one.
  The test of `update-plugins.sh` needs a checkout of the repository, `jq` and `rsync`.
  `-count=1` is needed because Go's test cache does not notice a change to the shell scripts.
- `scripts/selftest.sh` tests `scripts/run.sh`.

## License

Apache-2.0, see the `LICENSE` file at the root of the repository.
