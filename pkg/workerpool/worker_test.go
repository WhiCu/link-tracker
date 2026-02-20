package workerpool_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/logger"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/workerpool"
)

func TestNew(t *testing.T) {
	nopLog := logger.NewNOPSlog()

	Convey("New", t, func() {
		Convey("Should create a worker pool without errors", func() {
			wp := workerpool.New(2, func(t int) error { return nil }, 10, nopLog)
			So(wp, ShouldNotBeNil)
			wp.StopAndWait()
		})

		Convey("Should create a pool with the specified number of workers", func() {
			var started atomic.Int32
			ready := make(chan struct{})

			wp := workerpool.New(4, func(t int) error {
				started.Add(1)
				<-ready
				return nil
			}, 10, nopLog)

			for i := 0; i < 4; i++ {
				ok := wp.Serve(i)
				So(ok, ShouldBeTrue)
			}

			deadline := time.After(time.Second)
			for started.Load() < 4 {
				select {
				case <-deadline:
					t.Fatal("timed out waiting for workers to start")
				default:
					time.Sleep(time.Millisecond)
				}
			}
			So(started.Load(), ShouldEqual, int32(4))

			close(ready)
			wp.StopAndWait()
		})
	})
}

func TestServe(t *testing.T) {
	nopLog := logger.NewNOPSlog()

	Convey("Serve", t, func() {
		Convey("Should process all submitted tasks", func() {
			var processed atomic.Int32

			wp := workerpool.New(2, func(t int) error {
				processed.Add(1)
				return nil
			}, 100, nopLog)

			for i := 0; i < 50; i++ {
				ok := wp.Serve(i)
				So(ok, ShouldBeTrue)
			}

			wp.StopAndWait()
			So(processed.Load(), ShouldEqual, int32(50))
		})

		Convey("Should return false after pool is stopped", func() {
			wp := workerpool.New(1, func(t int) error { return nil }, 10, nopLog)
			wp.StopAndWait()

			ok := wp.Serve(1)
			So(ok, ShouldBeFalse)
		})

		Convey("Should be safe for concurrent use", func() {
			var processed atomic.Int32

			wp := workerpool.New(4, func(t int) error {
				processed.Add(1)
				return nil
			}, 100, nopLog)

			var wg sync.WaitGroup
			for i := 0; i < 100; i++ {
				wg.Add(1)
				go func(v int) {
					defer wg.Done()
					wp.Serve(v)
				}(i)
			}
			wg.Wait()
			wp.StopAndWait()

			So(processed.Load(), ShouldEqual, int32(100))
		})
	})
}

func TestStopAndWait(t *testing.T) {
	nopLog := logger.NewNOPSlog()

	Convey("StopAndWait", t, func() {
		Convey("Should wait for all tasks to complete", func() {
			var processed atomic.Int32

			wp := workerpool.New(2, func(t int) error {
				time.Sleep(10 * time.Millisecond)
				processed.Add(1)
				return nil
			}, 100, nopLog)

			for i := 0; i < 10; i++ {
				wp.Serve(i)
			}

			wp.StopAndWait()
			So(processed.Load(), ShouldEqual, int32(10))
		})

		Convey("Should be safe to call multiple times", func() {
			wp := workerpool.New(1, func(t int) error { return nil }, 10, nopLog)
			wp.Serve(1)

			wp.StopAndWait()
			So(func() { wp.StopAndWait() }, ShouldNotPanic)
		})
	})
}

func TestStopAndWaitContext(t *testing.T) {
	nopLog := logger.NewNOPSlog()

	Convey("StopAndWaitContext", t, func() {
		Convey("Should return nil when all tasks complete before deadline", func() {
			wp := workerpool.New(2, func(t int) error { return nil }, 10, nopLog)
			wp.Serve(1)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			err := wp.StopAndWaitContext(ctx)
			So(err, ShouldBeNil)
		})

		Convey("Should return context error when context is cancelled before tasks complete", func() {
			blocker := make(chan struct{})

			wp := workerpool.New(1, func(t int) error {
				<-blocker
				return nil
			}, 10, nopLog)
			wp.Serve(1)

			ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
			defer cancel()

			err := wp.StopAndWaitContext(ctx)
			So(err, ShouldEqual, context.DeadlineExceeded)

			close(blocker)
			wp.StopAndWait()
		})
	})
}

func TestErrorHandling(t *testing.T) {
	nopLog := logger.NewNOPSlog()

	Convey("Error handling", t, func() {
		Convey("Should continue processing after a task returns an error", func() {
			var processed atomic.Int32

			wp := workerpool.New(1, func(t int) error {
				processed.Add(1)
				if t == 0 {
					return errors.New("task error")
				}
				return nil
			}, 10, nopLog)

			wp.Serve(0)
			wp.Serve(1)
			wp.Serve(2)

			wp.StopAndWait()
			So(processed.Load(), ShouldEqual, int32(3))
		})

		Convey("Should recover from panics in worker functions", func() {
			var processed atomic.Int32

			wp := workerpool.New(1, func(t int) error {
				processed.Add(1)
				if t == 0 {
					panic("test panic")
				}
				return nil
			}, 10, nopLog)

			wp.Serve(0)
			wp.Serve(1)

			wp.StopAndWait()
			So(processed.Load(), ShouldEqual, int32(2))
		})
	})
}
