package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FoxInSpace8/shortener/internal/config"
	"github.com/FoxInSpace8/shortener/internal/handler"
	"github.com/FoxInSpace8/shortener/internal/repository"
	"github.com/FoxInSpace8/shortener/internal/service"
	"github.com/FoxInSpace8/shortener/internal/worker"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	rootCtx, rootCancel := context.WithCancel(context.Background())
	defer rootCancel()

	pg, err := repository.NewPostgresRepo(rootCtx, cfg.DatabaseURL)
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}
	redis := repository.NewRedisRepo(cfg.RedisAddr)
	defer redis.Close()

	svc := service.NewLinkService(pg, redis)

	statsWorker := worker.NewStatsWorker(rootCtx, redis, pg, log)
	defer statsWorker.Stop()

	h := handler.New(svc, statsWorker)

	r := gin.Default()
	r.POST("/api/v1/links", h.Create)
	r.GET("/api/v1/links/:code/stats", h.Stats)
	r.GET("/:code", h.Redirect)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("listen", "err", err)
			rootCancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case <-quit:
	case <-rootCtx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("http shutdown", "err", err)
	}
	// statsWorker.Stop() вызовется через defer - сделает финальный flush
	log.Info("shutdown complete")
}
