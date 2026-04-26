package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"net/url"
	"regexp"
	"strings"
)

var nonSafe = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// SlugForURL menghasilkan nama file aman dari URL:
//
//	https://cmlabs.co/about?ref=hero  ->  about-7f3a1b9c.html
//	https://cmlabs.co/                ->  index-2a8b1f0e.html
//
// Suffix SHA1[:8] dari full URL menjamin tidak ada collision (mis. query string).
func SlugForURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	path := ""
	if err == nil {
		path = u.Path
	}

	path = strings.Trim(path, "/")
	if path == "" {
		path = "index"
	}
	path = strings.ReplaceAll(path, "/", "_")
	path = nonSafe.ReplaceAllString(path, "-")
	if len(path) > 80 {
		path = path[:80]
	}

	sum := sha1.Sum([]byte(rawURL))
	suffix := hex.EncodeToString(sum[:])[:8]
	return path + "-" + suffix + ".html"
}

// HostOf mengembalikan host URL atau string kosong jika tidak valid.
func HostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Host)
}
