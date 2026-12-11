package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/config"
	"food_tinder/internal/di"
	"food_tinder/pkg/logger"
	"food_tinder/pkg/middleware"
)

const (
	shutdownContextTimeout = 10 * time.Second
	httpWriteTimeout       = 30 * time.Second
	httpReadTimeout        = 30 * time.Second
)

func main() {
	container := di.New()

	l := container.Logger()
	defer func(l *zap.Logger) {
		if err := l.Sync(); err != nil {
			log.Printf("can't sync zap logs: %s", err)
		}
	}(l)

	e := echo.New()
	e.Debug = container.Config().Debug
	e.HTTPErrorHandler = middleware.HTTPErrorHandler
	e.HideBanner = true
	e.HidePort = true

	e.Use(middleware.ZapLogger(container.Config().ServiceName, l))

	serverhttp.RegisterHandlers(e, serverhttp.NewStrictHandler(container.GetHTTPHandlers(), nil))

	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", container.Config().HTTPServerListenPort),
		Handler:      e,
		ReadTimeout:  httpReadTimeout,
		WriteTimeout: httpWriteTimeout,
		ErrorLog:     log.New(logger.NewHTTPServerLogger(l), "", 0),
	}

	l.Sugar().Infof("starting %s", container.Config().ServiceName)

	go func() {
		if err := e.StartServer(httpServer); err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.Fatal("can't start http server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	stopServers(l, quit, container.Config().Shutdown, e)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownContextTimeout)
	defer cancel()

	container.Shutdown(shutdownCtx)
}

func stopServers(
	l *zap.Logger,
	quit <-chan os.Signal,
	cfg config.ShutdownConfig,
	e *echo.Echo,
) {
	l.Info("shutdown service", zap.Duration("delay", cfg.Delay))

	select {
	case <-time.After(cfg.Delay):
	case <-quit:
	}

	stopCtx, cancel := context.WithTimeout(context.Background(), cfg.ServersStopTimeout)
	defer cancel()

	var wg sync.WaitGroup

	wg.Go(func() {
		if err := e.Shutdown(stopCtx); err != nil {
			l.Error("can't stop http server", zap.Error(err))
		}
	})

	wg.Wait()
}
