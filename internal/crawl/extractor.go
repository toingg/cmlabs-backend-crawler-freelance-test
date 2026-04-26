package crawl

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/utils"
)

// extractLinks mengembalikan list absolute URL same-host dari semua <a href> di halaman.
// Skema yang difilter: hanya http/https. Mailto, tel, javascript: dibuang.
func extractLinks(baseURL, html string) []string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil
	}

	seen := make(map[string]struct{})
	var out []string

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, ok := s.Attr("href")
		if !ok {
			return
		}
		href = strings.TrimSpace(href)
		if href == "" || strings.HasPrefix(href, "#") {
			return
		}
		lower := strings.ToLower(href)
		if strings.HasPrefix(lower, "mailto:") ||
			strings.HasPrefix(lower, "tel:") ||
			strings.HasPrefix(lower, "javascript:") {
			return
		}

		abs, err := utils.ResolveRef(baseURL, href)
		if err != nil {
			return
		}
		norm, err := utils.NormalizeURL(abs)
		if err != nil {
			return
		}
		// hanya http/https
		if !strings.HasPrefix(norm, "http://") && !strings.HasPrefix(norm, "https://") {
			return
		}
		if !utils.SameHost(baseURL, norm) {
			return
		}
		if _, dup := seen[norm]; dup {
			return
		}
		seen[norm] = struct{}{}
		out = append(out, norm)
	})

	return out
}
