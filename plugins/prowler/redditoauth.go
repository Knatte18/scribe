// redditoauth.go reads Reddit threads through the OAuth API, with an app's credentials from the environment.

package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Settings for Reddit's API.
const (
	// redditClientIDEnv names the environment variable with the app's client id.
	redditClientIDEnv = "PROWLER_REDDIT_CLIENT_ID"
	// redditClientSecretEnv names the environment variable with the app's client secret.
	redditClientSecretEnv = "PROWLER_REDDIT_CLIENT_SECRET"
	// redditUserAgentEnv names the environment variable that replaces the default User-Agent.
	redditUserAgentEnv        = "PROWLER_REDDIT_USER_AGENT"
	defaultRedditAPIUserAgent = "prowler/1.0"
	redditTokenURL            = "https://www.reddit.com/api/v1/access_token"
	redditOAuthHost           = "oauth.reddit.com"
	// redditTokenSafetyMargin is how long before its expiry a token is no longer used.
	redditTokenSafetyMargin = 60 * time.Second
)

// timeNow reads the clock.
// It is a variable so that the clock can be replaced.
var timeNow = time.Now

// redditCredentials returns the Reddit app's credentials from the environment.
// missing names each environment variable that is unset or blank, and is empty when both credentials are there.
func redditCredentials() (clientID, clientSecret string, missing []string) {
	clientID = strings.TrimSpace(os.Getenv(redditClientIDEnv))
	clientSecret = strings.TrimSpace(os.Getenv(redditClientSecretEnv))

	if clientID == "" {
		missing = append(missing, redditClientIDEnv)
	}
	if clientSecret == "" {
		missing = append(missing, redditClientSecretEnv)
	}

	return clientID, clientSecret, missing
}

// redditAPIUserAgent returns the User-Agent for requests to Reddit, from the environment when it is set there.
func redditAPIUserAgent() string {
	if userAgent := strings.TrimSpace(os.Getenv(redditUserAgentEnv)); userAgent != "" {
		return userAgent
	}
	// Reddit's API rules demand a User-Agent that names the program,
	// and limit one that poses as a browser much harder.
	return defaultRedditAPIUserAgent
}

// redditTokenCache holds one OAuth token until it expires.
// Its zero value holds none, and it is safe for concurrent use.
type redditTokenCache struct {
	mu        sync.Mutex
	token     string
	expiresAt time.Time
}

// redditTokens is the token cache of the whole process.
var redditTokens = &redditTokenCache{}

// reset empties the cache.
func (c *redditTokenCache) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.token = ""
	c.expiresAt = time.Time{}
}

// get returns a valid OAuth token for the credentials, a new one only when the cache holds none.
// Concurrent callers share one token request.
func (c *redditTokenCache) get(ctx context.Context, f fetcher, clientID, clientSecret string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.token != "" && timeNow().Before(c.expiresAt) {
		return c.token, nil
	}

	token, lifetime, err := requestRedditToken(ctx, f, clientID, clientSecret)
	if err != nil {
		return "", err
	}

	c.token = token
	c.expiresAt = timeNow().Add(lifetime - redditTokenSafetyMargin)
	return c.token, nil
}

// requestRedditToken returns a new OAuth token for the credentials, and how long Reddit says it lasts.
func requestRedditToken(ctx context.Context, f fetcher, clientID, clientSecret string) (token string, lifetime time.Duration, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, redditTokenURL, strings.NewReader("grant_type=client_credentials"))
	if err != nil {
		return "", 0, fmt.Errorf("build reddit token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", redditAPIUserAgent())
	basicAuth := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	req.Header.Set("Authorization", "Basic "+basicAuth)

	resp, err := f.do(req)
	if err != nil {
		return "", 0, fmt.Errorf("reddit token request failed: %w", err)
	}
	defer resp.Body.Close()

	// The errors below name the environment variables, since the credentials must not reach the output.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", 0, fmt.Errorf("reddit token request returned status %d; check %s and %s", resp.StatusCode, redditClientIDEnv, redditClientSecretEnv)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", 0, fmt.Errorf("decode reddit token response: %w", err)
	}
	if payload.AccessToken == "" {
		return "", 0, fmt.Errorf("reddit token response had no access_token; check %s and %s", redditClientIDEnv, redditClientSecretEnv)
	}

	return payload.AccessToken, time.Duration(payload.ExpiresIn) * time.Second, nil
}

// redditListing is a page of posts or comments as Reddit's API returns it.
type redditListing struct {
	Data struct {
		Children []redditChild `json:"children"`
	} `json:"data"`
}

// redditChild is one item in a listing.
type redditChild struct {
	// Kind is "t3" for a post, "t1" for a comment and "more" for a placeholder that stands for comments left out.
	Kind string      `json:"kind"`
	Data redditThing `json:"data"`
}

// redditThing holds the fields of a post or a comment.
// Those that belong only to the other kind are empty.
type redditThing struct {
	Title     string `json:"title"`
	Selftext  string `json:"selftext"`
	Author    string `json:"author"`
	Subreddit string `json:"subreddit"`
	Body      string `json:"body"`
	URL       string `json:"url"`
	Score     int    `json:"score"`
	// Replies is a listing, or an empty JSON string when there are none.
	Replies json.RawMessage `json:"replies"`
}

// redditReplies returns the items in raw, the replies field of a comment, or nil when it holds no listing.
func redditReplies(raw json.RawMessage) []redditChild {
	var listing redditListing
	if err := json.Unmarshal(raw, &listing); err != nil {
		return nil
	}
	return listing.Data.Children
}

// redditOAuthURL returns the OAuth API's address for the Reddit page at rawURL.
// rawURL must have a path, and its query and fragment are dropped.
func redditOAuthURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("parse reddit URL %q: %w", rawURL, err)
	}
	if u.Path == "" {
		return "", fmt.Errorf("reddit URL %q has no path", rawURL)
	}

	u.Scheme = "https"
	u.Host = redditOAuthHost
	u.Fragment = ""
	u.RawQuery = "raw_json=1&limit=100&depth=2"
	return u.String(), nil
}

// fetchRedditOAuthThread returns the Reddit thread at rawURL as markdown, read through the OAuth API.
// The app's credentials must be set in the environment.
func fetchRedditOAuthThread(ctx context.Context, f fetcher, rawURL string) (string, error) {
	clientID, clientSecret, missing := redditCredentials()
	if len(missing) > 0 {
		return "", fmt.Errorf("reddit oauth credentials missing: %s", strings.Join(missing, ", "))
	}

	token, err := redditTokens.get(ctx, f, clientID, clientSecret)
	if err != nil {
		return "", fmt.Errorf("acquire reddit oauth token: %w", err)
	}

	apiURL, err := redditOAuthURL(rawURL)
	if err != nil {
		return "", fmt.Errorf("build reddit oauth URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("build reddit oauth thread request: %w", err)
	}
	req.Header.Set("Authorization", "bearer "+token)
	req.Header.Set("User-Agent", redditAPIUserAgent())
	req.Header.Set("Accept", "application/json")

	resp, err := f.do(req)
	if err != nil {
		return "", fmt.Errorf("reddit oauth thread request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read reddit oauth thread response: %w", err)
	}

	listings, err := parseRedditListings(resp.StatusCode, body)
	if err != nil {
		return "", err
	}

	post, err := redditPostFromListings(listings)
	if err != nil {
		return "", err
	}
	return formatRedditThread(post, rawURL), nil
}

// parseRedditListings returns the listings in body, the OAuth API's answer with HTTP status statusCode.
func parseRedditListings(statusCode int, body []byte) ([]redditListing, error) {
	if statusCode < 200 || statusCode >= 300 {
		if reason, blocked := looksLikeBlockPage(string(body)); blocked {
			return nil, fmt.Errorf("reddit oauth thread request returned status %d (%s)", statusCode, reason)
		}
		return nil, fmt.Errorf("reddit oauth thread request returned status %d", statusCode)
	}

	var listings []redditListing
	if err := json.Unmarshal(body, &listings); err != nil {
		// Reddit may serve a wall as an HTML page with status 200.
		if reason, blocked := looksLikeBlockPage(string(body)); blocked {
			return nil, fmt.Errorf("reddit oauth thread response looked like a wall (%s) rather than json", reason)
		}
		return nil, fmt.Errorf("decode reddit oauth thread response: %w", err)
	}
	return listings, nil
}
