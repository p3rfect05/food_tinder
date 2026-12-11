package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type LogConfig struct {
	EnableStacktrace bool `envconfig:"FOOD_TINDER_LOG_ENABLE_STACKTRACE" default:"false"`
}

type ShutdownConfig struct {
	Delay              time.Duration `envconfig:"FOOD_TINDER_SHUTDOWN_DELAY" default:"5s"`
	ServersStopTimeout time.Duration `envconfig:"FOOD_TINDER_SHUTDOWN_SERVERS_STOP_TIMEOUT" default:"8s"`
}

type Config struct {
	Debug                      bool          `envconfig:"FOOD_TINDER_DEBUG" default:"false"`
	ServiceName                string        `envconfig:"FOOD_TINDER_SERVICE_NAME" default:"food-tinder"`
	HTTPServerListenPort       int           `envconfig:"FOOD_TINDER_HTTP_SERVER_LISTEN_PORT" default:"8080"`
	PostgresURL                string        `envconfig:"FOOD_TINDER_POSTGRES_URL" required:"true"`
	MaxProductScoresLimit      int           `envconfig:"FOOD_TINDER_MAX_PRODUCT_SCORES_LIMIT" default:"5000"`
	FoodjiMachineURL           string        `envconfig:"FOOD_TINDER_FOODJI_MACHINE_URL" default:"https://amperoid.tenants.foodji.io/machines/4bf115ee-303a-4089-a3ea-f6e7aae0ab94"`
	ProductsSyncerCycleTimeout time.Duration `envconfig:"FOOD_TINDER_PRODUCTS_SYNCER_CYCLE_TIMEOUT" default:"5m"`
	Log                        LogConfig
	Shutdown                   ShutdownConfig
}

func FromEnv() (*Config, error) {
	cfg := new(Config)

	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("error while parse env config | %w", err)
	}

	return cfg, nil
}
