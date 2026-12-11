package infinity_loop

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"food_tinder/internal/di"
	"food_tinder/pkg/logger"
)

type Worker interface {
	Exec(ctx context.Context) error
	Name() string
}

func Start(cmd Worker, shutdownTimeout time.Duration, container *di.DI) {
	l := container.Logger()

	l.Info("starting", zap.String("worker", cmd.Name()))

	workerCtx, workerCancel := context.WithCancel(context.Background())
	workerCtx = logger.NewContext(workerCtx, l)

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := cmd.Exec(workerCtx); err != nil {
			l.Fatal("failed to start worker", zap.String("worker", cmd.Name()), zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	l.Info("shutdown started", zap.String("worker", cmd.Name()))

	workerCancel()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	select {
	case <-done:
	case <-shutdownCtx.Done():
		l.Warn("worker shutdown timed out", zap.String("worker", cmd.Name()))
	}

	l.Info("shutdown container")
	container.Shutdown(shutdownCtx)
	l.Info("shutdown completed")
}
