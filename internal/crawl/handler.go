package crawl

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/base"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Discover(c *gin.Context) {
	var req DiscoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		base.ErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	resp, err := h.svc.Discover(c.Request.Context(), req)
	if err != nil {
		base.ErrorResponse(c, http.StatusBadGateway, "discover failed", err)
		return
	}
	base.SuccessResponse(c, http.StatusOK, "discover completed", resp)
}

func (h *Handler) Snapshot(c *gin.Context) {
	var req SnapshotRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		base.ErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	resp, err := h.svc.Snapshot(c.Request.Context(), req)
	if err != nil {
		base.ErrorResponse(c, http.StatusBadGateway, "snapshot failed", err)
		return
	}
	base.SuccessResponse(c, http.StatusOK, "snapshot completed", resp)
}

func (h *Handler) Crawl(c *gin.Context) {
	var req CrawlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		base.ErrorResponse(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	resp, err := h.svc.Crawl(c.Request.Context(), req)
	if err != nil {
		base.ErrorResponse(c, http.StatusBadGateway, "crawl failed", err)
		return
	}
	base.SuccessResponse(c, http.StatusOK, "crawl completed", resp)
}
