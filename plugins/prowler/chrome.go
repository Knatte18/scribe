// chrome.go locates a Chrome or Chromium executable on this machine.

package main

import "os"

// chromeCandidates lists well-known install locations, in the order they are tried.
var chromeCandidates = []string{
	"C:/Program Files/Google/Chrome/Application/chrome.exe",
	"C:/Program Files (x86)/Google/Chrome/Application/chrome.exe",
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/usr/bin/google-chrome",
	"/usr/bin/chromium-browser",
}

// findChromeExecutable returns the path of a Chrome or Chromium executable, or an empty string when there is none.
// A path in the CHROME_PATH environment variable wins over the well-known locations when it exists.
func findChromeExecutable() string {
	if configuredPath := os.Getenv("CHROME_PATH"); pathExists(configuredPath) {
		return configuredPath
	}

	for _, candidate := range chromeCandidates {
		if pathExists(candidate) {
			return candidate
		}
	}

	return ""
}

// pathExists reports whether path names a file or directory that exists.
func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
