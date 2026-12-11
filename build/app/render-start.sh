#!/bin/sh
set -e

migrate -path /migrations -database "$FOOD_TINDER_POSTGRES_URL" up
/app/worker/products_syncer &
exec /app/food-tinder
