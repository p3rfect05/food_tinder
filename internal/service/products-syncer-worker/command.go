package products_syncer_worker

import (
	"context"
	"time"

	"go.uber.org/zap"

	"food_tinder/internal/dto"
	"food_tinder/pkg/logger"
)

const (
	serviceName = "products-syncer"
	syncTimeout = 30 * time.Second
)

type FoodjiClient interface {
	GetMachineProducts(ctx context.Context) ([]dto.Product, error)
}

type PostgresStorage interface {
	UpsertProducts(ctx context.Context, products []dto.Product) error
}

type Syncer struct {
	foodjiClient    FoodjiClient
	postgresStorage PostgresStorage
	cycleTimeout    time.Duration
}

func New(
	foodjiClient FoodjiClient,
	postgresStorage PostgresStorage,
	cycleTimeout time.Duration,
) *Syncer {
	return &Syncer{
		foodjiClient:    foodjiClient,
		postgresStorage: postgresStorage,
		cycleTimeout:    cycleTimeout,
	}
}

func (s *Syncer) Name() string {
	return serviceName
}

func (s *Syncer) Exec(ctx context.Context) error {
	l := logger.FromContext(ctx)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			syncCtx, cancel := context.WithTimeout(ctx, syncTimeout)
			err := s.sync(syncCtx)
			cancel()

			if err != nil {
				l.Error("products sync error", zap.Error(err))
			}

			select {
			case <-ctx.Done():
				return nil
			case <-time.After(s.cycleTimeout):
			}
		}
	}
}

func (s *Syncer) sync(ctx context.Context) error {
	l := logger.FromContext(ctx)

	products, err := s.foodjiClient.GetMachineProducts(ctx)
	if err != nil {
		return err
	}

	if err = s.postgresStorage.UpsertProducts(ctx, products); err != nil {
		return err
	}

	l.Info("products synced", zap.Int("count", len(products)))

	return nil
}
