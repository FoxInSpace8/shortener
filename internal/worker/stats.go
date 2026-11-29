package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/FoxInSpace8/shortener/internal/repository"
)

const (
	flushInterval = 5 * time.Second
	batchSize     = 1000
)

type StatsWorker struct {
	cache *repository.RedisRepo
	pg    *repository.PostgresRepo
	log   *slog.Logger

	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewStatsWorker(
	parent context.Context,
	cache *repository.RedisRepo,
	pg *repository.PostgresRepo,
	log *slog.Logger,
) *StatsWorker {
	ctx, cancel := context.WithCancel(parent)
	w := &StatsWorker{
		cache:  cache,
		pg:     pg,
		log:    log,
		cancel: cancel,
	}
	w.wg.Add(1)
	go w.run(ctx)
	return w
}

// Stop инициирует graceful shutdown и ждёт завершения цикла
func (w *StatsWorker) Stop() {
	w.cancel()
	w.wg.Wait()
}

func (w *StatsWorker) run(ctx context.Context) {
	defer w.wg.Done()
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			// финальный flush перед выходом
			flushCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			w.flush(flushCtx)
			cancel()
			w.log.Info("stats worker stopped")
			return
		case <-ticker.C:
			w.flush(ctx)
		}
	}
}

// flush - одна итерация: забрать активные коды, слить счётчики, записать батч
func (w *StatsWorker) flush(ctx context.Context) {
	codes, err := w.cache.ActiveCodes(ctx)
	if err != nil {
		w.log.Error("active_codes read failed", "err", err)
		return
	}
	if len(codes) == 0 {
		return
	}

	// 1. Читаем и обнуляем счётчики. GETDEL атомарен
	type item struct {
		code  string
		count int64
	}
	items := make([]item, 0, len(codes))
	for _, code := range codes {
		n, err := w.cache.GetAndResetVisits(ctx, code)
		if err != nil {
			w.log.Error("getdel failed", "code", code, "err", err)
			continue
		}
		items = append(items, item{code: code, count: n})
	}

	// 2. Разбиваем на батчи и пишем в БД
	for start := 0; start < len(items); start += batchSize {
		end := start + batchSize
		if end > len(items) {
			end = len(items)
		}
		batch := items[start:end]

		codesBatch := make([]string, 0, len(batch))
		countsBatch := make([]int64, 0, len(batch))
		for _, it := range batch {
			if it.count <= 0 {
				continue
			}
			codesBatch = append(codesBatch, it.code)
			countsBatch = append(countsBatch, it.count)
		}

		if len(codesBatch) > 0 {
			if err := w.pg.AddVisitsBatch(ctx, codesBatch, countsBatch); err != nil {
				// при ошибке возвращаем счётчики обратно в Redis, чтобы не потерять
				for i, code := range codesBatch {
					_ = w.cache.IncrVisitBy(ctx, code, countsBatch[i])
				}
				w.log.Error("batch insert failed", "err", err, "size", len(codesBatch))
				continue
			}
		}

		// 3. Чистим active_codes у тех, у кого счётчик был 0 (никто не кликал)
		for _, it := range batch {
			if it.count == 0 {
				_ = w.cache.RemoveActiveCode(ctx, it.code)
			}
		}
	}
}
