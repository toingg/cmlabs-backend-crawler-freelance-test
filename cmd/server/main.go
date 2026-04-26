package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/toingg/cmlabs-backend-crawler-freelance-test/config"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/crawl"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/middleware"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/internal/storage"
	"github.com/toingg/cmlabs-backend-crawler-freelance-test/routes"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	// Wire dependencies
	httpFetcher := crawl.NewHTTPFetcher(time.Duration(cfg.DefaultTimeoutMS) * time.Millisecond)
	headlessFetcher := crawl.NewHeadlessFetcher(cfg.ChromePath, cfg.ChromeRemoteURL)
	defer headlessFetcher.Close()

	store := storage.NewFileStore(cfg.StorageDir)
	svc := crawl.NewService(cfg, httpFetcher, headlessFetcher, store)
	handler := crawl.NewHandler(svc)

	// gin.Default() = gin.New() + Logger + Recovery (bawaan Gin)
	r := gin.Default()
	r.Use(middleware.CORS())

	routes.Register(r, handler)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Graceful shutdown
	go func() {
		log.Printf("[server] listening on :%s\n", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[server] error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[server] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[server] shutdown error: %v\n", err)
	}
}
