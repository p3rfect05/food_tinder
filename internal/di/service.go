package di

import (
	product_service "food_tinder/internal/service/product-service"
	products_syncer_worker "food_tinder/internal/service/products-syncer-worker"
	session_service "food_tinder/internal/service/session-service"
	vote_service "food_tinder/internal/service/vote-service"
)

func (d *DI) GetSessionService() *session_service.Service {
	return session_service.New(
		d.GetPostgresStorage(),
	)
}

func (d *DI) GetVoteService() *vote_service.Service {
	return vote_service.New(
		d.GetPostgresStorage(),
		d.GetSessionService(),
	)
}

func (d *DI) GetProductService() *product_service.Service {
	return product_service.New(
		d.GetPostgresStorage(),
	)
}

func (d *DI) GetProductsSyncerCommand() *products_syncer_worker.Syncer {
	return products_syncer_worker.New(
		d.GetFoodjiClient(),
		d.GetPostgresStorage(),
		d.Config().ProductsSyncerCycleTimeout,
	)
}
