package workerpool

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
)

type WorkerPool[T any] struct {
	wg       sync.WaitGroup
	tasks    chan T
	workerFn func(T) error
	lock     sync.Mutex
	closed   bool

	log *slog.Logger
}

func New[T any](workers int, buf int, workerFn func(T) error, log *slog.Logger) *WorkerPool[T] {
	wp := &WorkerPool[T]{
		tasks:    make(chan T, buf),
		workerFn: workerFn,
		log:      log,
	}

	wp.wg.Add(workers)
	for i := range workers {
		workerLog := wp.log.With(slog.Int("workerID", i))
		go func() {
			defer wp.wg.Done()
			workerLog.Debug("worker started")
			for task := range wp.tasks {
				workerLog.Debug("task received")
				err := func() error {
					defer func() {
						if r := recover(); r != nil {
							workerLog.WithGroup("panic").Error("recovered panic in worker", slog.Any("ERR", r))
						}
					}()
					return workerFn(task)
				}()
				if err != nil {
					workerLog.Error("task failed", slog.String("ERR", err.Error()))
				}
				workerLog.Debug("task processed")
			}
			workerLog.Debug("worker stopped")
		}()
	}

	wp.log.Debug("worker pool created", slog.Int("workers", workers), slog.Int("buf", buf))
	return wp
}

func (wp *WorkerPool[T]) Serve(task T) bool {
	wp.lock.Lock()
	defer wp.lock.Unlock()
	if wp.closed {
		return false
	}
	wp.tasks <- task
	return true
}

func (wp *WorkerPool[T]) StopAndWait() {
	wp.lock.Lock()
	if wp.closed {
		wp.lock.Unlock()
		return
	}
	wp.closed = true
	close(wp.tasks)
	wp.lock.Unlock()

	wp.wg.Wait()
}

func (wp *WorkerPool[T]) StopAndWaitContext(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		wp.StopAndWait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("stop and wait context done: %w", ctx.Err())
	}
}
