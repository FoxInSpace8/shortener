package worker

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/FoxInSpace8/shortener/internal/repository"
)

type VisitEvent struct {
	Code string
}

type StatsWorker struct {
	events chan VisitEvent
	cache  *repository.RedisRepo
	pg     *repository.PostgresRepo
	wg     sync.WaitGroup
}

func NewStatsWorker(cache *repository.RedisRepo, pg *repository.PostgresRepo, workers int) *StatsWorker {
	w := &StatsWorker{
		events: make(chan VisitEvent, 1024),
		cache:  cache,
		pg:     pg,
	}
	for i := 0; i < workers; i++ {
		w.wg.Add(1)
		go w.run(context.Background())
	}
	return w
}

func (w *StatsWorker) Publish(code string) {
	select {
	case w.events <- VisitEvent{Code: code}:
	default:
		log.Println("stats channel full, dropping event")
	}
}

func (w *StatsWorker) run(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.flush(ctx)
		}
	}
}

func (w *StatsWorker) flush(ctx context.Context) {
	// В реальном проекте - список активных кодов. Для простоты: заглушка.
	_ = w.pg
}
