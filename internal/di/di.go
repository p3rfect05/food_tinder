package di

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"food_tinder/internal/config"
	"food_tinder/pkg/logger"
)

type DI struct {
	pgConn *pgxpool.Pool

	config *config.Config
	logger *zap.Logger
}

func New() *DI {
	return &DI{}
}

func (d *DI) Config() *config.Config {
	if d.config != nil {
		return d.config
	}

	cfg, err := config.FromEnv()
	if err != nil {
		panic(fmt.Errorf("get config from env: %w", err))
	}

	d.config = cfg

	return d.config
}

func (d *DI) Logger() *zap.Logger {
	if d.logger != nil {
		return d.logger
	}

	d.logger = logger.CreateZapLogger(
		d.Config().Debug,
		d.Config().Log.EnableStacktrace,
	)

	_ = zap.ReplaceGlobals(d.logger)

	return d.logger
}
