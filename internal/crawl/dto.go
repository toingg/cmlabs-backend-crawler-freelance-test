package crawl

// RenderMode menentukan strategi pengambilan HTML.
type RenderMode string

const (
	RenderAuto     RenderMode = "auto"
	RenderHTTP     RenderMode = "http"
	RenderHeadless RenderMode = "headless"
)

// DiscoverRequest body untuk POST /api/discover
type DiscoverRequest struct {
	URL      string     `json:"url" binding:"required,url"`
	MaxDepth int        `json:"max_depth"`
	MaxPages int        `json:"max_pages"`
	Render   RenderMode `json:"render"`
}

type DiscoverResponse struct {
	Seed       string   `json:"seed"`
	Discovered []string `json:"discovered"`
	Count      int      `json:"count"`
	ElapsedMS  int64    `json:"elapsed_ms"`
}

// SnapshotRequest body untuk POST /api/snapshot
type SnapshotRequest struct {
	URL    string     `json:"url" binding:"required,url"`
	Render RenderMode `json:"render"`
	WaitMS int        `json:"wait_ms"`
}

type SnapshotResponse struct {
	URL          string `json:"url"`
	RenderedWith string `json:"rendered_with"`
	FilePath     string `json:"file_path"`
	SizeBytes    int    `json:"size_bytes"`
	ElapsedMS    int64  `json:"elapsed_ms"`
}

// CrawlRequest body untuk POST /api/crawl
type CrawlRequest struct {
	URL         string     `json:"url" binding:"required,url"`
	MaxDepth    int        `json:"max_depth"`
	MaxPages    int        `json:"max_pages"`
	Render      RenderMode `json:"render"`
	WaitMS      int        `json:"wait_ms"`
	Concurrency int        `json:"concurrency"`
}

type CrawlResult struct {
	URL          string `json:"url"`
	FilePath     string `json:"file_path,omitempty"`
	RenderedWith string `json:"rendered_with,omitempty"`
	SizeBytes    int    `json:"size_bytes,omitempty"`
	Error        string `json:"error,omitempty"`
}

type CrawlResponse struct {
	Seed      string        `json:"seed"`
	Total     int           `json:"total"`
	Succeeded int           `json:"succeeded"`
	Failed    int           `json:"failed"`
	Results   []CrawlResult `json:"results"`
	ElapsedMS int64         `json:"elapsed_ms"`
}
