package main

import (
	"log"
	"time"

	"go.uber.org/zap"

	"food_tinder/internal/di"
	"food_tinder/internal/worker/infinity_loop"
)

const shutdownContextTimeout = 30 * time.Second

func main() {
	container := di.New()

	l := container.Logger()
	defer func(l *zap.Logger) {
		if err := l.Sync(); err != nil {
			log.Printf("can't sync zap logs: %s", err)
		}
	}(l)

	cmd := container.GetProductsSyncerCommand()

	infinity_loop.Start(cmd, shutdownContextTimeout, container)
}
