//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
	dockernetwork "github.com/moby/moby/api/types/network"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

type Postgres struct {
	dsn     string
	network *testcontainers.DockerNetwork
}

type MigratedPostgres struct {
	db    Postgres
	image string
}

type ServiceDependencies struct {
	postgres MigratedPostgres
	redis    *redis.RedisContainer
}

type Service struct {
	url    string
	client *http.Client
	redis  *redis.RedisContainer
}

func StartPostgres(t testing.TB) Postgres {
	t.Helper()

	ctx := t.Context()
	nw, err := network.New(ctx)
	testcontainers.CleanupNetwork(t, nw)
	require.NoError(t, err, "create Docker network")

	const name = "users"

	db, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(name),
		postgres.WithUsername(name),
		postgres.WithPassword(name),
		postgres.BasicWaitStrategies(),
		bindLoopback("5432/tcp"),
		network.WithNetwork([]string{"postgres"}, nw),
	)
	testcontainers.CleanupContainer(t, db)
	require.NoError(t, err, "start PostgreSQL")

	return Postgres{
		dsn:     fmt.Sprintf("postgres://%s:%s@postgres:5432/%s?sslmode=disable", name, name, name),
		network: nw,
	}
}

func (db Postgres) Migrate(t testing.TB) MigratedPostgres {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	migrator, err := testcontainers.Run(
		ctx,
		"",
		testcontainers.WithDockerfile(testcontainers.FromDockerfile{
			Context:        "../..",
			BuildLogWriter: t.Output(),
		}),
		testcontainers.WithCmd("/app/migrate"),
		testcontainers.WithEnv(map[string]string{
			"DATABASE_URL": db.dsn,
		}),
		network.WithNetwork(nil, db.network),
		testcontainers.WithWaitStrategy(wait.ForExit()),
	)
	cleanupContainer(t, migrator)
	require.NoError(t, err, "build image and run migrations")

	state, err := migrator.State(ctx)
	require.NoError(t, err, "inspect migration container")
	require.Zero(t, state.ExitCode, "migration container exit code")

	return MigratedPostgres{
		db:    db,
		image: migrator.Image,
	}
}

func (m MigratedPostgres) StartRedis(t testing.TB) ServiceDependencies {
	t.Helper()

	cache, err := redis.Run(
		t.Context(),
		"redis:7.4-alpine",
		bindLoopback("6379/tcp"),
		network.WithNetwork([]string{"redis"}, m.db.network),
	)
	testcontainers.CleanupContainer(t, cache)
	require.NoError(t, err, "start Redis")

	return ServiceDependencies{
		postgres: m,
		redis:    cache,
	}
}

func WithSessionTTLSeconds(seconds int) testcontainers.ContainerCustomizer {
	return testcontainers.WithEnv(map[string]string{
		"SESSION_TTL_SECONDS": strconv.Itoa(seconds),
	})
}

func (d ServiceDependencies) StartService(t testing.TB, options ...testcontainers.ContainerCustomizer) Service {
	t.Helper()

	const port = "8080/tcp"

	config := []testcontainers.ContainerCustomizer{
		testcontainers.WithEnv(map[string]string{
			"DATABASE_URL":  d.postgres.db.dsn,
			"REDIS_URL":     "redis://redis:6379/0",
			"HTTP_ADDR":     "0.0.0.0:8080",
			"PUBLIC_ORIGIN": "https://users.example.test",
		}),
		testcontainers.WithExposedPorts(port),
		bindLoopback(port),
		network.WithNetwork(nil, d.postgres.db.network),
		testcontainers.WithWaitStrategy(
			wait.ForHTTP("/internal/auth/session").
				WithPort(port).
				WithStatusCodeMatcher(func(status int) bool {
					return status == http.StatusUnauthorized
				}),
		),
	}

	ctx := t.Context()
	service, err := testcontainers.Run(ctx, d.postgres.image, append(config, options...)...)
	cleanupContainer(t, service)
	require.NoError(t, err, "start users-service")

	url, err := service.PortEndpoint(ctx, port, "http")
	require.NoError(t, err, "get users-service URL")

	client := &http.Client{Timeout: 15 * time.Second}
	t.Cleanup(client.CloseIdleConnections)

	return Service{
		url:    url,
		client: client,
		redis:  d.redis,
	}
}

func (s Service) API() *Client {
	return &Client{
		url:  s.url,
		http: s.client,
	}
}

func (s Service) StopRedis(t testing.TB) {
	t.Helper()
	require.NoError(t, s.redis.Stop(t.Context(), nil), "stop Redis")
}

func bindLoopback(port string) testcontainers.CustomizeRequestOption {
	return testcontainers.WithHostConfigModifier(func(config *container.HostConfig) {
		config.PortBindings = dockernetwork.PortMap{
			dockernetwork.MustParsePort(port): {
				{HostIP: netip.MustParseAddr("127.0.0.1")},
			},
		}
	})
}

func cleanupContainer(t testing.TB, instance *testcontainers.DockerContainer) {
	t.Helper()
	testcontainers.CleanupContainer(t, instance)

	if instance == nil {
		return
	}

	t.Cleanup(func() {
		if !t.Failed() {
			return
		}

		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()

		logs, err := instance.Logs(ctx)
		if err != nil {
			t.Logf("read container logs: %v", err)
			return
		}

		defer func() { _ = logs.Close() }()

		if _, err := io.Copy(t.Output(), logs); err != nil {
			t.Logf("copy container logs: %v", err)
		}
	})
}
