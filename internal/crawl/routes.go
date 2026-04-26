package crawl

import "github.com/gin-gonic/gin"

// RegisterRoutes pasang endpoint crawl di router group yang diberikan.
func RegisterRoutes(rg *gin.RouterGroup, h *Handler) {
	rg.POST("/discover", h.Discover)
	rg.POST("/snapshot", h.Snapshot)
	rg.POST("/crawl", h.Crawl)
}
