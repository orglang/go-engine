package it

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v5"
	"github.com/rs/xid"
	"github.com/samber/do/v2"
	"github.com/spf13/viper"

	"orglang/go-engine/internal/app/web"
	"orglang/go-engine/internal/bootstrap"
	"orglang/go-engine/internal/lib/db"
	"orglang/go-engine/internal/lib/kv"
	"orglang/go-engine/internal/lib/lf"
	"orglang/go-engine/internal/pool"
	"orglang/go-engine/internal/proc"
	progadapter "orglang/go-engine/internal/prog/adapter"
)

type testHarness struct {
	Client  *http.Client
	BaseURL string
}

type testConfigLoader struct {
	config *viper.Viper
}

func (l testConfigLoader) Load(key string, dst any) error {
	return l.config.UnmarshalKey(key, dst)
}

func newTestHarness(t *testing.T) *testHarness {
	t.Helper()

	h, _ := newTestHarnessWithDatabase(t)
	return h
}

func newTestHarnessWithDatabase(t *testing.T) (*testHarness, string) {
	t.Helper()

	suite, err := getTestSuite(t.Context())
	if err != nil {
		t.Fatalf("initialize integration test suite: %v", err)
	}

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
	config.Set("storage", map[string]any{
		"protocol": map[string]any{
			"mode": "postgres",
			"postgres": map[string]any{"url": databaseURL},
		},
		"driver": map[string]any{
			"mode": "pgx",
			"pgx":  map[string]any{"max_conns": 8},
		},
	})
	configPackage := do.Package(func(i do.Injector) {
		do.ProvideValue[kv.Loader](i, testConfigLoader{config: config})
		do.ProvideValue[*echo.Echo](i, echo.New())
	})
	application, err := bootstrap.NewWithPackages(
		lf.Package,
		web.Package,
		configPackage,
		db.Package,
		pool.Package,
		proc.Package,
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

	server, err := do.Invoke[*echo.Echo](application.Container())
	if err != nil {
		t.Fatalf("resolve application HTTP handler: %v", err)
	}

	if err := application.Start(t.Context()); err != nil {
		t.Fatalf("start application for database %q: %v", database, err)
	}

	httpServer := httptest.NewTestServer(t, server)
	return &testHarness{
		Client:  httpServer.Client(),
		BaseURL: "http://engine.test",
	}, database
}

func TestIntegrationCreateAndRetrieveProcessType(t *testing.T) {
	t.Parallel()

	h := newTestHarness(t)
	typeQN := fmt.Sprintf("integration.test.%s", xid.New().String())
	body := fmt.Sprintf("{\"type_qn\":%q,\"type_expr\":{\"kind\":\"one\"}}", typeQN)

	response, err := h.Client.Post(
		h.BaseURL+"/api/v1/processes/types",
		"application/json",
		strings.NewReader(body),
	)
	if err != nil {
		t.Fatalf("create process type through HTTP: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create process type status = %d, want %d", response.StatusCode, http.StatusCreated)
	}

	var created map[string]json.RawMessage
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatalf("decode created process type reference: %v", err)
	}
	var typeID string
	if err := json.Unmarshal(created["type_id"], &typeID); err != nil {
		t.Fatalf("decode created process type id: %v", err)
	}
	if typeID == "" {
		t.Fatal("create process type response did not contain type_id")
	}

	retrieved, err := h.Client.Get(h.BaseURL + "/api/v1/processes/types/" + typeID)
	if err != nil {
		t.Fatalf("retrieve process type through HTTP: %v", err)
	}
	defer retrieved.Body.Close()
	if retrieved.StatusCode != http.StatusOK {
		t.Fatalf("retrieve process type status = %d, want %d", retrieved.StatusCode, http.StatusOK)
	}
}

func TestIntegrationParallelDatabaseIsolation(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"first", "second"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			suite, err := getTestSuite(t.Context())
			if err != nil {
				t.Fatalf("initialize integration test suite: %v", err)
			}
			h, databaseName := newTestHarnessWithDatabase(t)
			pool, err := pgxpool.New(t.Context(), suite.databaseURL(databaseName))
			if err != nil {
				t.Fatalf("connect to isolated database: %v", err)
			}
			t.Cleanup(pool.Close)

			if _, err := pool.Exec(t.Context(), "CREATE TABLE it_parallel_probe (value text NOT NULL)"); err != nil {
				t.Fatalf("create per-test probe table: %v", err)
			}
			if _, err := pool.Exec(t.Context(), "INSERT INTO it_parallel_probe (value) VALUES ($1)", name); err != nil {
				t.Fatalf("insert per-test probe row: %v", err)
			}

			var database string
			if err := pool.QueryRow(t.Context(), "SELECT current_database()").Scan(&database); err != nil {
				t.Fatalf("read current database: %v", err)
			}
			if database != databaseName {
				t.Fatalf("connected to database %q, want isolated database %q", database, databaseName)
			}
		})
	}
}
