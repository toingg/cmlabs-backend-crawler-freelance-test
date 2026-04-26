package utils

import (
	"net/url"
	"strings"
)

// NormalizeURL mengembalikan bentuk URL kanonis untuk dedup:
// - lowercase scheme & host
// - drop fragment (#...)
// - trim trailing slash di path (kecuali "/")
// - hapus default port (80/443)
func NormalizeURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", err
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	u.Fragment = ""

	// Drop default ports
	host := u.Host
	if (u.Scheme == "http" && strings.HasSuffix(host, ":80")) ||
		(u.Scheme == "https" && strings.HasSuffix(host, ":443")) {
		u.Host = strings.SplitN(host, ":", 2)[0]
	}

	// Trim trailing slash kecuali root
	if len(u.Path) > 1 && strings.HasSuffix(u.Path, "/") {
		u.Path = strings.TrimRight(u.Path, "/")
	}
	return u.String(), nil
}

// SameHost cek apakah a dan b punya host yang sama (case-insensitive,
// www. dianggap sama dgn root).
func SameHost(a, b string) bool {
	ua, err1 := url.Parse(a)
	ub, err2 := url.Parse(b)
	if err1 != nil || err2 != nil {
		return false
	}
	return stripWWW(strings.ToLower(ua.Host)) == stripWWW(strings.ToLower(ub.Host))
}

func stripWWW(h string) string {
	return strings.TrimPrefix(h, "www.")
}

// ResolveRef gabungkan URL relatif terhadap base.
func ResolveRef(base, ref string) (string, error) {
	bu, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	ru, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return "", err
	}
	return bu.ResolveReference(ru).String(), nil
}
