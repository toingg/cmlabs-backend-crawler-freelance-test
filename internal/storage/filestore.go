package storage

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/utils"
)

// FileStore menyimpan HTML hasil snapshot ke filesystem.
type FileStore struct {
	root string
}

func NewFileStore(root string) *FileStore {
	return &FileStore{root: root}
}

// Save menulis HTML ke <root>/<host>/<slug>.html secara atomic dan menyisipkan
// header komentar metadata. Mengembalikan path relatif terhadap working dir.
func (s *FileStore) Save(rawURL, html, mode string) (string, int, error) {
	host := utils.HostOf(rawURL)
	if host == "" {
		return "", 0, fmt.Errorf("invalid url: %s", rawURL)
	}

	dir := filepath.Join(s.root, host)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, fmt.Errorf("mkdir: %w", err)
	}

	name := utils.SlugForURL(rawURL)
	finalPath := filepath.Join(dir, name)
	tmpPath := finalPath + ".tmp"

	header := fmt.Sprintf("<!-- crawled: %s @ %s via %s -->\n",
		rawURL, time.Now().UTC().Format(time.RFC3339), mode)
	body := header + cleanSnapshot(html, rawURL)

	if err := os.WriteFile(tmpPath, []byte(body), 0o644); err != nil {
		return "", 0, fmt.Errorf("write tmp: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return "", 0, fmt.Errorf("rename: %w", err)
	}
	return finalPath, len(body), nil
}

// cleanSnapshot memproses HTML sebelum disimpan:
//  1. Inject <base href="origin/"> agar relative URL (gambar, CSS) resolve ke domain asli
//  2. Hapus <script> external/inline (kecuali JSON-LD) agar page tidak crash saat dibuka lokal
//     — konten + styling tetap utuh karena sudah di-render oleh chromedp
func cleanSnapshot(html, rawURL string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		// fallback tanpa parsing
		return injectBaseString(html, rawURL)
	}

	// 1. Inject <base href> jika belum ada
	if doc.Find("base").Length() == 0 {
		u, perr := url.Parse(rawURL)
		if perr == nil && u.Host != "" {
			origin := u.Scheme + "://" + u.Host + "/"
			doc.Find("head").PrependHtml(fmt.Sprintf(`<base href="%s">`, origin))
		}
	}

	// 2. Hapus <script> external/inline, pertahankan JSON-LD & application/json
	doc.Find("script").Each(func(_ int, s *goquery.Selection) {
		t, _ := s.Attr("type")
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "application/ld+json" || t == "application/json" {
			return // pertahankan structured data
		}
		s.Remove()
	})

	// 3. Inject CSS untuk:
	//    a) Force-show elemen yang disembunyikan oleh scroll-reveal / AOS / GSAP
	//    b) Sembunyikan modal/popup/cookie-banner overlay
	snapshotCSS := `<style id="__snapshot_fix__">
/* Force-show scroll-animated elements */
[data-aos],[data-sal],[data-animate],[data-scroll],
.aos-init,.aos-animate,.sal-animate,
.reveal,.reveal-item,.fade-up,.fade-in,.slide-in,.slide-up,
.is-hidden-initially,.js-hidden,.will-animate,.before-animate {
  opacity: 1 !important;
  transform: none !important;
  visibility: visible !important;
  transition: none !important;
  animation-play-state: paused !important;
}
/* Hide popup / modal / cookie overlays */
[class*="cookie-banner"],[class*="cookie-bar"],[class*="cookie-consent"],
[id*="cookie"],[id*="gdpr"],[id*="consent"],
[class*="modal-backdrop"],[class*="modal-overlay"],[class*="overlay-backdrop"],
[class*="popup-overlay"],[class*="lightbox-overlay"] {
  display: none !important;
}
</style>`
	doc.Find("head").AppendHtml(snapshotCSS)

	// 4. Inject script kecil: block navigasi SPA, handle #hash sebagai scrollIntoView lokal
	u, _ := url.Parse(rawURL)
	snapshotJS := fmt.Sprintf(`<script id="__snapshot_nav__">
(function(){
  var host = %q;
  document.addEventListener('click', function(e) {
    var a = e.target.closest('a');
    if (!a) return;
    var href = a.getAttribute('href') || '';
    if (href.startsWith('javascript:') || href === '') return;
    // Hash anchor: scroll ke elemen lokal, jangan navigasi keluar
    if (href.startsWith('#')) {
      e.preventDefault();
      var id = href.slice(1);
      var el = document.getElementById(id) || document.querySelector('[name="'+id+'"]');
      if (el) el.scrollIntoView({behavior:'smooth', block:'start'});
      return;
    }
    try {
      var target = new URL(href, location.href);
      if (target.hostname === host || target.hostname === '') {
        // Same-host SPA route: cek apakah ada hash, kalau ada scroll lokal
        if (target.hash) {
          e.preventDefault();
          var el2 = document.getElementById(target.hash.slice(1));
          if (el2) el2.scrollIntoView({behavior:'smooth', block:'start'});
        } else {
          e.preventDefault();
        }
      } else {
        e.preventDefault();
        window.open(target.href, '_blank', 'noopener');
      }
    } catch(_) {}
  }, true);
})();
</script>`, u.Host)
	doc.Find("body").AppendHtml(snapshotJS)

	out, err := doc.Html()
	if err != nil {
		return html
	}
	return out
}

// injectBaseString adalah fallback string-only jika goquery gagal parse.
func injectBaseString(html, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return html
	}
	origin := u.Scheme + "://" + u.Host + "/"
	baseTag := fmt.Sprintf(`<base href="%s">`, origin)
	lower := strings.ToLower(html)
	if strings.Contains(lower, "<base ") {
		return html
	}
	if idx := strings.Index(lower, "<head>"); idx != -1 {
		after := idx + len("<head>")
		return html[:after] + baseTag + html[after:]
	}
	return baseTag + html
}
