package main

import (
	"context"
	"log"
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

	ctx := context.Background()
	pg, err := repository.NewPostgresRepo(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	redis := repository.NewRedisRepo(cfg.RedisAddr)
	defer redis.Close()

	svc := service.NewLinkService(pg, redis)
	statsWorker := worker.NewStatsWorker(redis, pg, 4)

	h := handler.New(svc, statsWorker)

	r := gin.Default()
	r.POST("/api/v1/links", h.Create)
	r.GET("/api/v1/links/:code/stats", h.Stats)
	r.GET("/:code", h.Redirect)

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("shutdown complete")
}
