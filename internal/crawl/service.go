package crawl

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/toingg/cmlabs-backend-crawler-freelance-test/config"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/storage"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/utils"
)

// Service mengorkestrasi fetcher + storage untuk 3 endpoint.
type Service struct {
	cfg      *config.Config
	http     *HTTPFetcher
	headless *HeadlessFetcher
	store    *storage.FileStore
}

func NewService(cfg *config.Config, http *HTTPFetcher, headless *HeadlessFetcher, store *storage.FileStore) *Service {
	return &Service{cfg: cfg, http: http, headless: headless, store: store}
}

// fetchWithMode return (html, modeUsed, error). Mode "auto" jalankan detector.
func (s *Service) fetchWithMode(ctx context.Context, rawURL string, mode RenderMode, waitMS int) (string, string, error) {
	switch mode {
	case RenderHTTP:
		body, _, err := s.http.Fetch(ctx, rawURL)
		return body, "http", err
	case RenderHeadless:
		body, err := s.headless.Fetch(ctx, rawURL, waitMS)
		return body, "headless", err
	default: // auto
		body, status, err := s.http.Fetch(ctx, rawURL)
		if err == nil && !needsHeadless(body, status) {
			return body, "http", nil
		}
		// fallback headless
		hbody, herr := s.headless.Fetch(ctx, rawURL, waitMS)
		if herr != nil {
			if err != nil {
				return "", "", fmt.Errorf("http: %v; headless: %w", err, herr)
			}
			return "", "", fmt.Errorf("headless: %w", herr)
		}
		return hbody, "headless", nil
	}
}

// Snapshot ambil HTML 1 URL dan simpan ke disk.
func (s *Service) Snapshot(ctx context.Context, req SnapshotRequest) (*SnapshotResponse, error) {
	start := time.Now()

	url, err := utils.NormalizeURL(req.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	mode := req.Render
	if mode == "" {
		mode = RenderAuto
	}
	wait := req.WaitMS
	if wait <= 0 {
		wait = s.cfg.DefaultWaitMS
	}

	body, used, err := s.fetchWithMode(ctx, url, mode, wait)
	if err != nil {
		return nil, err
	}

	path, size, err := s.store.Save(url, body, used)
	if err != nil {
		return nil, fmt.Errorf("save: %w", err)
	}

	return &SnapshotResponse{
		URL:          url,
		RenderedWith: used,
		FilePath:     path,
		SizeBytes:    size,
		ElapsedMS:    time.Since(start).Milliseconds(),
	}, nil
}

// Discover BFS same-host. Stop kalau sudah max_pages atau depth > max_depth.
func (s *Service) Discover(ctx context.Context, req DiscoverRequest) (*DiscoverResponse, error) {
	start := time.Now()

	seed, err := utils.NormalizeURL(req.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	maxDepth := req.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 2
	}
	maxPages := req.MaxPages
	if maxPages <= 0 {
		maxPages = 50
	}
	mode := req.Render
	if mode == "" {
		mode = RenderAuto
	}

	type item struct {
		url   string
		depth int
	}

	visited := map[string]struct{}{seed: {}}
	queue := []item{{url: seed, depth: 0}}
	discovered := []string{seed}

	for len(queue) > 0 && len(discovered) < maxPages {
		cur := queue[0]
		queue = queue[1:]

		if cur.depth >= maxDepth {
			continue
		}

		body, _, err := s.fetchWithMode(ctx, cur.url, mode, s.cfg.DefaultWaitMS)
		if err != nil {
			continue // skip page yang gagal di-fetch tapi tetap return yang udah ketemu
		}

		for _, link := range extractLinks(cur.url, body) {
			if _, ok := visited[link]; ok {
				continue
			}
			visited[link] = struct{}{}
			discovered = append(discovered, link)
			queue = append(queue, item{url: link, depth: cur.depth + 1})
			if len(discovered) >= maxPages {
				break
			}
		}
	}

	return &DiscoverResponse{
		Seed:       seed,
		Discovered: discovered,
		Count:      len(discovered),
		ElapsedMS:  time.Since(start).Milliseconds(),
	}, nil
}

// Crawl = Discover + Snapshot semua hasil paralel (worker pool via semaphore).
func (s *Service) Crawl(ctx context.Context, req CrawlRequest) (*CrawlResponse, error) {
	start := time.Now()

	disc, err := s.Discover(ctx, DiscoverRequest{
		URL:      req.URL,
		MaxDepth: req.MaxDepth,
		MaxPages: req.MaxPages,
		Render:   req.Render,
	})
	if err != nil {
		return nil, err
	}

	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = s.cfg.MaxConcurrency
	}
	// Headless berat → clamp
	if req.Render == RenderHeadless && concurrency > 2 {
		concurrency = 2
	}

	mode := req.Render
	if mode == "" {
		mode = RenderAuto
	}
	wait := req.WaitMS
	if wait <= 0 {
		wait = s.cfg.DefaultWaitMS
	}

	sem := make(chan struct{}, concurrency)
	resultsCh := make(chan CrawlResult, len(disc.Discovered))
	var wg sync.WaitGroup

	for _, u := range disc.Discovered {
		wg.Add(1)
		sem <- struct{}{}
		go func(target string) {
			defer wg.Done()
			defer func() { <-sem }()

			body, used, ferr := s.fetchWithMode(ctx, target, mode, wait)
			if ferr != nil {
				resultsCh <- CrawlResult{URL: target, Error: ferr.Error()}
				return
			}
			path, size, serr := s.store.Save(target, body, used)
			if serr != nil {
				resultsCh <- CrawlResult{URL: target, Error: serr.Error()}
				return
			}
			resultsCh <- CrawlResult{
				URL:          target,
				FilePath:     path,
				RenderedWith: used,
				SizeBytes:    size,
			}
		}(u)
	}

	wg.Wait()
	close(resultsCh)

	results := make([]CrawlResult, 0, len(disc.Discovered))
	succeeded, failed := 0, 0
	for r := range resultsCh {
		if r.Error != "" {
			failed++
		} else {
			succeeded++
		}
		results = append(results, r)
	}

	return &CrawlResponse{
		Seed:      disc.Seed,
		Total:     len(disc.Discovered),
		Succeeded: succeeded,
		Failed:    failed,
		Results:   results,
		ElapsedMS: time.Since(start).Milliseconds(),
	}, nil
}
