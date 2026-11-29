# Integration tests

The package starts one PostgreSQL Testcontainer and initializes its migration
template before running tests. All tests in this package therefore require Docker
(or a compatible Testcontainers runtime), including tests that only exercise HTTP
adapters.

Follow the repository's [testing standards](../../docs/testing-standards.md).

## Run locally and in CI

From the repository root, with Docker (or a compatible Testcontainers runtime)
available:

    mise run binaries:integration-test

The same command is used locally and in CI; the mise task runs with
`-parallel 4`. To tune concurrency, run the underlying `go test` command with a
different `-parallel` value. Starting PostgreSQL and applying the template migrations
have a five-minute timeout; suite cleanup and per-test database cleanup each
have a one-minute timeout.

## Add an integration test

Use `newTestHarness(t)` from a test in package `it`. It returns an independently
composed application, an in-memory HTTP test server, and an HTTP client. Each
harness gets its own isolated database; the database name and connection details
remain internal to the harness.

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
behavior rather than depending on database internals.

Call `t.Parallel()` at the start of tests that do not depend on shared mutable
state. Database cloning is synchronized only around `CREATE DATABASE ... TEMPLATE`;
test bodies and HTTP requests remain concurrent. Database names are generated
independently for every harness.

## Lifecycle and timeouts

`TestMain` starts the shared `postgres:17.11-alpine3.24` Testcontainer before
running any tests. It applies the repository's `db/postgres/owner` migrations to
`it_template` through the `golang-migrate` Go API and its embedded `io/fs` source,
then clones that immutable template for each test. The Compose workflow continues
to use the migration Docker image; the integration test harness does not need to
build it.

Per-test cleanup runs in this order:

1. Close the `httptest.NewTestServer` (registered by the standard library).
2. Stop the application and its connection pools.
3. Drop the test database. If application connections remain open, dropping the
   database fails and reports the leaked-session problem.

The shared container is terminated by `TestMain` after all tests finish. Use
`go test -timeout` to set the overall test-process deadline; use `-parallel`
to tune concurrent test execution. Setup and cleanup errors fail the test run
instead of silently reusing a shared database.
