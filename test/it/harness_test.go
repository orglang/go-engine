package it

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"net/url"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	templateDatabase = "it_template"
	postgresUser     = "postgres"
	postgresPassword = "postgres"
	setupTimeout     = 5 * time.Minute
	cleanupTimeout   = time.Minute
)

type testSuite struct {
	container testcontainers.Container
	admin     *pgxpool.Pool
	host      string
	port      string
	dbMu      sync.Mutex
}

var (
	suiteOnce sync.Once
	shared    *testSuite
	suiteErr  error
)

// TestMain owns the one-container-per-package lifecycle. The container is
// started lazily so tests that do not need PostgreSQL can run without Docker.
func TestMain(m *testing.M) {
	code := m.Run()
	if err := closeTestSuite(); err != nil {
		fmt.Fprintf(os.Stderr, "close integration test suite: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func getTestSuite(ctx context.Context) (*testSuite, error) {
	suiteOnce.Do(func() {
		shared, suiteErr = startTestSuite(ctx)
	})
	return shared, suiteErr
}

func startTestSuite(parent context.Context) (_ *testSuite, err error) {
	ctx, cancel := context.WithTimeout(parent, setupTimeout)
	defer cancel()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:17.11-alpine3.24",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_USER":     postgresUser,
				"POSTGRES_PASSWORD": postgresPassword,
				"POSTGRES_DB":       "postgres",
			},
			WaitingFor: wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(setupTimeout),
		},
		Started: true,
	})
	if err != nil {
		return nil, fmt.Errorf("start PostgreSQL testcontainer: %w", err)
	}

	keepContainer := false
	defer func() {
		if !keepContainer {
			terminateCtx, terminateCancel := context.WithTimeout(context.Background(), cleanupTimeout)
			defer terminateCancel()
			if terminateErr := container.Terminate(terminateCtx); terminateErr != nil {
				err = errors.Join(err, fmt.Errorf("terminate PostgreSQL after setup failure: %w", terminateErr))
			}
		}
	}()

	host, err := container.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("resolve PostgreSQL container host: %w", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return nil, fmt.Errorf("resolve PostgreSQL mapped port: %w", err)
	}

	s := &testSuite{container: container, host: host, port: port.Port()}
	s.admin, err = openPool(ctx, s.databaseURL("postgres"))
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL testcontainer: %w", err)
	}
	if err := s.prepareTemplate(ctx); err != nil {
		s.admin.Close()
		return nil, err
	}

	keepContainer = true
	return s, nil
}

func (s *testSuite) databaseURL(database string) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=disable",
		postgresUser,
		postgresPassword,
		net.JoinHostPort(s.host, s.port),
		database,
	)
}

func openPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 8
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func (s *testSuite) prepareTemplate(ctx context.Context) error {
	templateID := pgx.Identifier{templateDatabase}.Sanitize()
	if _, err := s.admin.Exec(ctx, "CREATE DATABASE "+templateID); err != nil {
		return fmt.Errorf("create migration template database: %w", err)
	}

	migrationURL := fmt.Sprintf(
		"postgres://%s:%s@localhost:5432/%s?sslmode=disable&x-multi-statement=true",
		postgresUser,
		postgresPassword,
		templateDatabase,
	)
	sourceURL, err := migrationSourceURL()
	if err != nil {
		return fmt.Errorf("resolve PostgreSQL migration source: %w", err)
	}
	m, err := migrate.New(sourceURL, s.databaseURL(templateDatabase))
	if err != nil {
		return fmt.Errorf("initialize PostgreSQL migrations: %w", err)
	}
	migrationErr := m.Up()
	sourceErr, databaseErr := m.Close()
	if migrationErr != nil && !errors.Is(migrationErr, migrate.ErrNoChange) {
		return fmt.Errorf("run PostgreSQL owner migrations: %w", migrationErr)
	}
	if err := errors.Join(sourceErr, databaseErr); err != nil {
		return fmt.Errorf("close PostgreSQL migration resources: %w", err)
	}

	var templateSessions int
	if err := s.admin.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = $1", templateDatabase).Scan(&templateSessions); err != nil {
		return fmt.Errorf("check migration template sessions: %w", err)
	}
	if templateSessions != 0 {
		return fmt.Errorf("migration template still has %d active sessions", templateSessions)
	}
	return nil
}

func migrationSourceURL() (string, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("locate integration test working directory: %w", err)
	}
	migrationsDir, err := filepath.Abs(filepath.Join(workingDir, "..", "..", "db", "postgres", "owner"))
	if err != nil {
		return "", fmt.Errorf("resolve PostgreSQL owner migrations directory: %w", err)
	}
	return (&url.URL{Scheme: "file", Path: migrationsDir}).String(), nil
}

func (s *testSuite) createDatabase(ctx context.Context, name string) error {
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	query := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize() +
		" WITH TEMPLATE " + pgx.Identifier{templateDatabase}.Sanitize()
	if _, err := s.admin.Exec(ctx, query); err != nil {
		return fmt.Errorf("clone template database %q: %w", name, err)
	}
	return nil
}

func (s *testSuite) dropDatabase(ctx context.Context, name string) error {
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	_, terminateErr := s.admin.Exec(ctx,
		"SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()",
		name,
	)
	_, dropErr := s.admin.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize())
	return errors.Join(terminateErr, dropErr)
}

func closeTestSuite() error {
	if shared == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()

	shared.admin.Close()
	if err := shared.container.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate PostgreSQL testcontainer: %w", err)
	}
	return nil
}
