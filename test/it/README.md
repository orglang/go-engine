# Integration tests

The package uses one PostgreSQL Testcontainer per test process. The container and
migration template are initialized lazily on the first test that needs a database;
tests that only exercise HTTP adapters do not require Docker.

## Run locally and in CI

From the repository root, with Docker (or a compatible Testcontainers runtime)
available:

    mise run binaries:integration-test

The same command is used locally and in CI; the mise task runs with
`-parallel 4`. To tune concurrency, run the underlying `go test` command with a
different `-parallel` value. Building the migration image and starting the suite
container have a five-minute timeout; suite cleanup and per-test database
cleanup each have a one-minute timeout.

## Add an integration test

Use `newTestHarness(t)` from a test in package `it`. It returns an independently
composed application, an in-memory HTTP test server, an HTTP client, and the
test database name/URL.

    func TestIntegrationExample(t *testing.T) {
        t.Parallel()

        h := newTestHarness(t)
        response, err := h.Client.Get(h.BaseURL + "/")
        if err != nil {
            t.Fatal(err)
        }
        defer response.Body.Close()
        if response.StatusCode != http.StatusOK {
            t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
        }
    }

Each call clones the immutable `it_template` database, so a test can freely
insert data, advance sequences, take locks, and change its schema. Do not connect
tests to the template database. Prefer testing externally observable HTTP
behavior; use the returned database URL only when a focused database assertion
is needed.

Call `t.Parallel()` at the start of tests that do not depend on shared mutable
state. Database cloning is synchronized only around `CREATE DATABASE ... TEMPLATE`;
test bodies and HTTP requests remain concurrent. Database names are generated
independently for every harness.

## Lifecycle and timeouts

The suite builds the repository's `db/postgres/migrations.Dockerfile` once for
its PostgreSQL Testcontainer. It runs the same `migrate` CLI and
`file:///migrations/owner` source used by the Compose workflow against the
`it_template` database, then clones that immutable template for each test.
Per-test cleanup runs in this order:

1. Close the `httptest.NewTestServer` (registered by the standard library).
2. Stop the application and its connection pools.
3. Terminate any remaining sessions and drop the test database.

The shared container is terminated by `TestMain` after all tests finish. Use
`go test -timeout` to set the overall test-process deadline; use `-parallel`
to tune concurrent test execution. Setup and cleanup errors fail the test run
instead of silently reusing a shared database.
