FROM golang:bookworm AS base
WORKDIR /app

RUN mkdir /out

COPY go.mod .
COPY go.sum .
RUN go mod download

FROM base AS build
ENV APP_NAME="food-tinder"

WORKDIR /app
ADD . /app

COPY build/app/migrations /out/migrations

RUN --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags "-s -w" -o /out/${APP_NAME} cmd/${APP_NAME}/*.go \
    && go build -ldflags "-s -w" -o /out/worker/products_syncer cmd/worker/products-syncer/*.go

FROM migrate/migrate:latest AS migrator

FROM debian:bookworm-slim AS release
ENV APP_NAME="food-tinder"

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=migrator /usr/local/bin/migrate /usr/local/bin/migrate
COPY --from=build /out/migrations /migrations

WORKDIR /app

COPY --from=build /out/${APP_NAME} /app/
COPY --from=build /out/worker /app/worker
COPY --chmod=755 build/app/render-start.sh /app/render-start.sh

CMD ["/app/food-tinder"]
