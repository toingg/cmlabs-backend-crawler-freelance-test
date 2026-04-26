package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/crawl"
)

// Register memasang semua route fitur ke gin engine.
func Register(r *gin.Engine, crawlHandler *crawl.Handler) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	crawl.RegisterRoutes(api, crawlHandler)
}
