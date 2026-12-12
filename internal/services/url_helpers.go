package services

import (
	"net"
	"net/url"
	"strings"
)

func ensureHTTPScheme(rawURL string) string {
	normalizedURL := strings.TrimSpace(rawURL)
	if normalizedURL == "" {
		return ""
	}

	lowerURL := strings.ToLower(normalizedURL)
	if strings.HasPrefix(lowerURL, "http://") || strings.HasPrefix(lowerURL, "https://") {
		return normalizedURL
	}
	if strings.HasPrefix(normalizedURL, "//") {
		return "https:" + normalizedURL
	}

	return "https://" + normalizedURL
}

func toggleWWW(rawURL string) (string, bool) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil || parsedURL.Host == "" {
		return "", false
	}

	hostname := parsedURL.Hostname()
	if hostname == "" || net.ParseIP(hostname) != nil {
		return "", false
	}

	if strings.HasPrefix(strings.ToLower(hostname), "www.") {
		parsedURL.Host = parsedURL.Host[len("www."):]
	} else {
		parsedURL.Host = "www." + parsedURL.Host
	}

	return parsedURL.String(), true
}
