package di

import (
	"food_tinder/internal/repository/foodji"
	"food_tinder/internal/repository/postgres"
)

func (d *DI) GetPostgresStorage() *postgres.Storage {
	return postgres.NewStorage(d.GetPgDatabase())
}

func (d *DI) GetFoodjiClient() *foodji.Client {
	return foodji.New(d.Config().FoodjiMachineURL)
}
