package it

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/xid"
	"github.com/samber/do/v2"
	"github.com/spf13/viper"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	ownermigrations "orglang/go-engine/db/postgres/owner"
	agencyroot "orglang/go-engine/internal/adt/agcyroot"
	"orglang/go-engine/internal/app/web"
	"orglang/go-engine/internal/bootstrap"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/kv"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/pool"
	"orglang/go-engine/internal/proc"
	progadapter "orglang/go-engine/internal/prog/adapter"
)

const (
	templateDatabase = "it_template"
	postgresUser     = "postgres"
	postgresPassword = "postgres"
	setupTimeout     = 5 * time.Minute
	cleanupTimeout   = time.Minute
)

type testSuite struct {
	postgres testcontainers.Container
	dba      *pgxpool.Pool
	host     string
	port     string
	dbMu     sync.Mutex
}

var suite testSuite

// TestMain owns the one-container-per-package lifecycle.
func TestMain(m *testing.M) {
	if err := suite.setUp(context.Background()); err != nil {
		log.Printf("set up integration test suite: %v", err)
		os.Exit(1)
	}

	code := m.Run()
	if err := suite.tearDown(); err != nil {
		log.Printf("tear down integration test suite: %v", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}

func (s *testSuite) setUp(parent context.Context) (err error) {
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
		return fmt.Errorf("start PostgreSQL testcontainer: %w", err)
	}

	s.postgres = container
	setupComplete := false
	cleanupParent := context.WithoutCancel(parent)
	defer func() {
		if setupComplete {
			return
		}

		terminateCtx, terminateCancel := context.WithTimeout(cleanupParent, cleanupTimeout)
		defer terminateCancel()
		if terminateErr := container.Terminate(terminateCtx); terminateErr != nil {
			err = errors.Join(err, fmt.Errorf("terminate PostgreSQL after setup failure: %w", terminateErr))
		}
		s.postgres = nil
	}()

	host, err := container.Host(ctx)
	if err != nil {
		return fmt.Errorf("resolve PostgreSQL container host: %w", err)
	}
	port, err := container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return fmt.Errorf("resolve PostgreSQL mapped port: %w", err)
	}

	s.host = host
	s.port = port.Port()
	s.dba, err = openPool(ctx, s.databaseURL("postgres"))
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL testcontainer: %w", err)
	}
	if err := s.prepareTemplate(ctx); err != nil {
		s.dba.Close()
		s.dba = nil
		return err
	}

	setupComplete = true
	return nil
}

func (s *testSuite) tearDown() error {
	ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
	defer cancel()

	if s.dba != nil {
		s.dba.Close()
		s.dba = nil
	}
	if s.postgres == nil {
		return nil
	}
	if err := s.postgres.Terminate(ctx); err != nil {
		return fmt.Errorf("terminate PostgreSQL testcontainer: %w", err)
	}
	s.postgres = nil
	return nil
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
	connPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := connPool.Ping(ctx); err != nil {
		connPool.Close()
		return nil, err
	}
	return connPool, nil
}

func (s *testSuite) prepareTemplate(ctx context.Context) error {
	templateID := pgx.Identifier{templateDatabase}.Sanitize()
	if _, err := s.dba.Exec(ctx, "CREATE DATABASE "+templateID); err != nil {
		return fmt.Errorf("create migration template database: %w", err)
	}

	source, err := iofs.New(ownermigrations.FS, ".")
	if err != nil {
		return fmt.Errorf("initialize embedded PostgreSQL migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, s.databaseURL(templateDatabase)+"&x-multi-statement=true")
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
	if err := s.dba.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = $1", templateDatabase).Scan(&templateSessions); err != nil {
		return fmt.Errorf("check migration template sessions: %w", err)
	}
	if templateSessions != 0 {
		return fmt.Errorf("migration template still has %d active sessions", templateSessions)
	}
	return nil
}

func (s *testSuite) createDatabase(ctx context.Context, name string) error {
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	query := "CREATE DATABASE " + pgx.Identifier{name}.Sanitize() +
		" WITH TEMPLATE " + pgx.Identifier{templateDatabase}.Sanitize()
	if _, err := s.dba.Exec(ctx, query); err != nil {
		return fmt.Errorf("clone template database %q: %w", name, err)
	}
	return nil
}

func (s *testSuite) dropDatabase(ctx context.Context, name string) error {
	s.dbMu.Lock()
	defer s.dbMu.Unlock()

	if _, err := s.dba.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()); err != nil {
		return fmt.Errorf("drop test database %q: %w", name, err)
	}
	return nil
}

type testHarness struct {
	Client      *http.Client
	BaseURL     string
	DatabaseURL string
}

type testConfigLoader struct {
	config *viper.Viper
}

func (l testConfigLoader) Load(key string, dst any) error {
	return l.config.UnmarshalKey(key, dst)
}

func newTestHarness(t *testing.T) *testHarness {
	t.Helper()

	database := "it_" + xid.New().String()
	databaseURL := suite.databaseURL(database)
	if err := suite.createDatabase(t.Context(), database); err != nil {
		t.Fatalf("create test database %q: %v", database, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		if err := suite.dropDatabase(ctx, database); err != nil {
			t.Errorf("drop test database %q: %v", database, err)
		}
	})

	config := viper.New()
	config.Set("exchange", map[string]any{
		"protocol": map[string]any{
			"modes": []string{"http"},
		},
	})
	config.Set("diagnostic", map[string]any{"level": "debug"})
	config.Set("storage", map[string]any{
		"protocol": map[string]any{
			"mode":     "postgres",
			"postgres": map[string]any{"url": databaseURL},
		},
		"driver": map[string]any{
			"mode": "pgx",
			"pgx":  map[string]any{"max_conns": 8},
		},
	})
	mux := http.NewServeMux()
	configPackage := do.Package(func(i do.Injector) {
		do.ProvideValue[kv.Loader](i, testConfigLoader{config: config})
		do.ProvideValue[*http.ServeMux](i, mux)
	})
	application, err := bootstrap.NewWithPackages(
		lf.Package,
		web.Package,
		configPackage,
		db.Package,
		pool.Package,
		proc.Package,
		agencyroot.Package,
		progadapter.Package,
	)
	if err != nil {
		t.Fatalf("compose application for database %q: %v", database, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), cleanupTimeout)
		defer cancel()
		if err := application.Stop(ctx); err != nil {
			t.Errorf("stop application for database %q: %v", database, err)
		}
	})

	server, err := do.Invoke[*http.ServeMux](application.Container())
	if err != nil {
		t.Fatalf("resolve application HTTP handler: %v", err)
	}

	if err := application.Start(t.Context()); err != nil {
		t.Fatalf("start application for database %q: %v", database, err)
	}

	httpServer := httptest.NewTestServer(t, server)
	return &testHarness{
		Client:      httpServer.Client(),
		BaseURL:     "http://engine.test",
		DatabaseURL: databaseURL,
	}
}
