package it

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	postgresImage    = "postgres:17.11-alpine3.24"
	templateDatabase = "it_template"
	postgresUser     = "postgres"
	postgresPassword = "postgres"
	setupTimeout     = 2 * time.Minute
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
			Image:        postgresImage,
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
	s.admin, err = openPool(ctx, s.databaseURL("postgres"), false)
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

func openPool(ctx context.Context, dsn string, simpleProtocol bool) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 8
	if simpleProtocol {
		config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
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

	migrationPool, err := openPool(ctx, s.databaseURL(templateDatabase), true)
	if err != nil {
		return fmt.Errorf("connect to migration template database: %w", err)
	}
	migrationDir, err := ownerMigrationDirectory()
	if err != nil {
		migrationPool.Close()
		return err
	}

	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		migrationPool.Close()
		return fmt.Errorf("read PostgreSQL migrations: %w", err)
	}

	applied := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		migration, readErr := os.ReadFile(filepath.Join(migrationDir, entry.Name()))
		if readErr != nil {
			migrationPool.Close()
			return fmt.Errorf("read migration %s: %w", entry.Name(), readErr)
		}

		tx, beginErr := migrationPool.Begin(ctx)
		if beginErr != nil {
			migrationPool.Close()
			return fmt.Errorf("begin migration %s: %w", entry.Name(), beginErr)
		}
		if _, execErr := tx.Exec(ctx, string(migration)); execErr != nil {
			_ = tx.Rollback(ctx)
			migrationPool.Close()
			return fmt.Errorf("apply migration %s: %w", entry.Name(), execErr)
		}
		if commitErr := tx.Commit(ctx); commitErr != nil {
			migrationPool.Close()
			return fmt.Errorf("commit migration %s: %w", entry.Name(), commitErr)
		}
		applied++
	}
	migrationPool.Close()

	if applied == 0 {
		return fmt.Errorf("no up migrations found in %s", migrationDir)
	}
	return nil
}

func ownerMigrationDirectory() (string, error) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("locate integration harness source file")
	}
	return filepath.Join(filepath.Dir(source), "..", "..", "db", "postgres", "owner"), nil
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
