package infra

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/zap"

	"food_tinder/gen/serverhttp"
	"food_tinder/internal/repository/postgres"
	product_service "food_tinder/internal/service/product-service"
	session_service "food_tinder/internal/service/session-service"
	vote_service "food_tinder/internal/service/vote-service"
	"food_tinder/internal/transport/httptransport"
	list_product_scores "food_tinder/internal/transport/httptransport/products/list-product-scores"
	create_session "food_tinder/internal/transport/httptransport/sessions/create-session"
	list_session_votes "food_tinder/internal/transport/httptransport/votes/list-session-votes"
	upsert_vote "food_tinder/internal/transport/httptransport/votes/upsert-vote"
	"food_tinder/pkg/middleware"
)

type TestEnv struct {
	BaseURL string
	Client  *http.Client
	Storage *postgres.Storage
}

// NewTestEnv starts an isolated PostgreSQL container, applies migrations,
// and boots the Echo HTTP server via httptest. All resources are torn down
// automatically via t.Cleanup in LIFO order.
func NewTestEnv(t *testing.T) *TestEnv {
	t.Helper()

	dsn := startPostgres(t)
	runMigrations(t, dsn)

	pool, err := pgxpool.New(t.Context(), dsn)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	storage := postgres.NewStorage(pool)

	sessionSvc := session_service.New(storage)
	voteSvc := vote_service.New(storage, sessionSvc)
	productSvc := product_service.New(storage)

	handlers := httptransport.New(
		create_session.New(sessionSvc, true),
		upsert_vote.New(voteSvc, true),
		list_session_votes.New(voteSvc, true),
		list_product_scores.New(productSvc, true, 5000),
	)

	e := echo.New()
	e.Debug = true
	e.HTTPErrorHandler = middleware.HTTPErrorHandler
	e.Use(middleware.ZapLogger("food-tinder-test", zap.NewNop()))
	serverhttp.RegisterHandlers(e, serverhttp.NewStrictHandler(handlers, nil))

	srv := httptest.NewServer(e)
	t.Cleanup(srv.Close)

	return &TestEnv{
		BaseURL: srv.URL,
		Client:  srv.Client(),
		Storage: storage,
	}
}

func startPostgres(t *testing.T) string {
	t.Helper()

	const (
		user     = "postgres"
		password = "postgres"
		dbName   = "food_tinder"
	)

	ctr, err := testcontainers.GenericContainer(t.Context(), testcontainers.GenericContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     user,
			"POSTGRES_PASSWORD": password,
			"POSTGRES_DB":       dbName,
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithPollInterval(200 * time.Millisecond).
			WithStartupTimeout(60 * time.Second),
		Started: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() { testcontainers.CleanupContainer(t, ctr) })

	host, err := ctr.Host(t.Context())
	require.NoError(t, err)

	port, err := ctr.MappedPort(t.Context(), "5432")
	require.NoError(t, err)

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, password, host, port.Port(), dbName)
}

func runMigrations(t *testing.T, dsn string) {
	t.Helper()

	_, thisFile, _, _ := runtime.Caller(0)
	migrationsDir := filepath.Join(filepath.Dir(thisFile), "..", "..", "build", "app", "migrations")

	m, err := migrate.New("file://"+migrationsDir, dsn+"&x-multi-statement=true")
	require.NoError(t, err)
	defer func() { _, _ = m.Close() }()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		require.NoError(t, err)
	}
}
