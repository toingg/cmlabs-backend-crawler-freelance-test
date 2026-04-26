package crawl

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// HeadlessFetcher membungkus chromedp dengan 1 shared browser allocator.
// Mendukung dua mode:
//   - Remote: connect ke Chrome yang jalan di Docker via CHROME_REMOTE_URL (ws://...)
//   - Local:  spawn Chrome lokal (CHROME_PATH atau auto-detect)
type HeadlessFetcher struct {
	allocCtx   context.Context
	cancel     context.CancelFunc
	once       sync.Once
	chromePath string
	remoteURL  string
}

func NewHeadlessFetcher(chromePath, remoteURL string) *HeadlessFetcher {
	return &HeadlessFetcher{chromePath: chromePath, remoteURL: remoteURL}
}

func (h *HeadlessFetcher) init() {
	h.once.Do(func() {
		if h.remoteURL != "" {
			// Mode remote: connect ke Chrome container via WebSocket
			h.allocCtx, h.cancel = chromedp.NewRemoteAllocator(context.Background(), h.remoteURL)
			return
		}
		// Mode local: spawn Chrome/Chromium lokal
		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
			chromedp.UserAgent(userAgent),
		)
		if h.chromePath != "" {
			opts = append(opts, chromedp.ExecPath(h.chromePath))
		}
		h.allocCtx, h.cancel = chromedp.NewExecAllocator(context.Background(), opts...)
	})
}

// Close mematikan browser allocator. Panggil sekali saat shutdown.
func (h *HeadlessFetcher) Close() {
	if h.cancel != nil {
		h.cancel()
	}
}

// Fetch buka tab baru, navigate, tunggu body ready + sleep waitMS, return outerHTML.
func (h *HeadlessFetcher) Fetch(ctx context.Context, rawURL string, waitMS int) (string, error) {
	h.init()

	tabCtx, cancelTab := chromedp.NewContext(h.allocCtx)
	defer cancelTab()

	if waitMS <= 0 {
		waitMS = 1500
	}

	var html string
	err := chromedp.Run(tabCtx,
		chromedp.Navigate(rawURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(time.Duration(waitMS)*time.Millisecond),
		// Tekan Escape untuk dismiss popup/modal sebelum scroll
		chromedp.KeyEvent(kb.Escape),
		chromedp.Sleep(200*time.Millisecond),
		// Gradual scroll dengan re-measure agar lazy-load + infinite scroll ter-trigger penuh
		chromedp.Evaluate(`
			(function(){
				window.__scrollDone = false;
				var pos = 0;
				var step = 600;
				var stableCount = 0;
				var lastHeight = 0;
				var t = setInterval(function(){
					pos += step;
					window.scrollTo(0, pos);
					var h = document.body.scrollHeight;
					if(pos >= h){
						if(h === lastHeight){ stableCount++; } else { stableCount = 0; }
						lastHeight = h;
						if(stableCount >= 3){ clearInterval(t); window.__scrollDone = true; }
					}
				}, 150);
			})();
		`, nil),
		chromedp.Poll(`window.__scrollDone === true`, nil, chromedp.WithPollingTimeout(15*time.Second)),
		// Force-load semua lazy <img>: copy data-src/data-srcset → src/srcset, hapus loading="lazy"
		chromedp.Evaluate(`
			(function(){
				var imgs = document.querySelectorAll('img');
				imgs.forEach(function(img){
					['data-src','data-original','data-lazy-src','data-defer-src'].forEach(function(a){
						var v = img.getAttribute(a);
						if(v && !img.src) img.src = v;
					});
					['data-srcset','data-lazy-srcset'].forEach(function(a){
						var v = img.getAttribute(a);
						if(v && !img.srcset) img.srcset = v;
					});
					img.removeAttribute('loading');
				});
				// Source di <picture>
				document.querySelectorAll('source[data-srcset]').forEach(function(s){
					s.srcset = s.getAttribute('data-srcset');
				});
			})();
		`, nil),
		chromedp.Sleep(1500*time.Millisecond),
		// Scroll kembali ke atas
		chromedp.Evaluate(`window.scrollTo(0, 0)`, nil),
		chromedp.Sleep(300*time.Millisecond),
		chromedp.OuterHTML("html", &html, chromedp.ByQuery),
	)
	if err != nil {
		return "", fmt.Errorf("chromedp: %w", err)
	}
	_ = ctx
	return html, nil
}
