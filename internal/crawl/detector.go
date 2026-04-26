package crawl

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// needsHeadless mengembalikan true kalau halaman terindikasi SPA shell (perlu di-render).
//
// Heuristik:
//   - Root SPA shell ada: #root, #app, #__next, app-root, ng-app
//   - Script __NEXT_DATA__ / __NUXT__ / __remixContext (SSR framework bootstrap)
//   - <body> ada tapi text content < 200 char
//   - <noscript> berisi pesan "enable JavaScript" / "requires JavaScript"
func needsHeadless(html string, status int) bool {
	if html == "" {
		return true
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return true
	}

	body := doc.Find("body")
	if body.Length() == 0 {
		return true
	}

	// 1. SPA shell selector — cek tanpa batasan text length
	spaShells := []string{"#root", "#app", "#__next", "app-root", "[ng-app]", "[data-reactroot]"}
	for _, sel := range spaShells {
		if doc.Find(sel).Length() > 0 {
			return true
		}
	}

	// 2. Framework bootstrap script (Next.js Pages/App Router, Nuxt, Remix, Vite SPA)
	frameworkMarkers := []string{
		"__NEXT_DATA__",  // Next.js Pages Router
		"self.__next_f",  // Next.js App Router (13+)
		"/_next/static/", // Next.js static asset path
		"__NUXT__",       // Nuxt.js
		"__remixContext", // Remix
		"__vite_",        // Vite SPA
		"window.__INITIAL_STATE__",
		"gatsby-focus-wrapper", // Gatsby
	}
	rawHTML := strings.ToLower(html)
	for _, marker := range frameworkMarkers {
		if strings.Contains(rawHTML, strings.ToLower(marker)) {
			return true
		}
	}

	// 3. Body text terlalu pendek → skeleton
	text := strings.TrimSpace(body.Text())
	if len(text) < 200 {
		return true
	}

	// 4. Pesan noscript "JavaScript required"
	noscriptText := strings.ToLower(doc.Find("noscript").Text())
	if strings.Contains(noscriptText, "enable javascript") ||
		strings.Contains(noscriptText, "javascript is required") ||
		strings.Contains(noscriptText, "requires javascript") {
		return true
	}

	// 5xx atau 0 → coba headless sekali
	if status >= 500 || status == 0 {
		return true
	}

	return false
}
