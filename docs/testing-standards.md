# Testing standards

Tests are organized by the behavior they prove, not by a requirement to repeat every scenario at every layer.

## Unit tests

- Test domain behavior and invariants in `core` packages without HTTP, database, or dependency-injection infrastructure.
- Test adapters in isolation when the behavior belongs to the adapter: request validation, DTO conversion, expression conversion, serialization, and HTTP status mapping.
- Prefer small fakes or stubs for ports when testing application services. Assert the service's decisions and interactions, not the implementation details of the fake.
- Cover each supported expression variant and malformed input at the conversion/validation boundary where it is interpreted.
- Keep tests deterministic; do not use network services or a real database for ordinary unit tests.

## Integration tests

- The canonical home for integration tests is `test/it`. Add cross-component, HTTP-plus-persistence, and real-PostgreSQL integration coverage there, using its shared harness.
- Integration tests in other packages must be rare exceptions. Use one only when the integration boundary is inherently package-local and moving the test to `test/it` would obscure or prevent testing that boundary. Explain the reason in the test or its accompanying comment.
- Use real PostgreSQL only when correctness depends on behavior that a unit test or fake cannot faithfully establish: SQL constraints, query semantics, transaction commit/rollback, or concurrency/isolation behavior.
- Do not add tests merely to prove that PostgreSQL or Ent works, or duplicate unit-test cases against a real database without a distinct risk being covered.
- Prefer a small number of representative persistence and transaction scenarios over exhaustively repeating domain and conversion cases.
- Reuse `test/it` and its test utilities; do not introduce another database lifecycle mechanism.

## End-to-end tests

- Use E2E tests for a small number of important externally observable workflows across the public HTTP API and application wiring. These belong in `test/e2e`.
- Assert the public contract: routes, status codes, response shape, and important lifecycle outcomes.
- Keep integration tests in `test/it` focused on integration boundaries such as HTTP-plus-persistence and PostgreSQL semantics; keep full externally observable workflows in `test/e2e`.
- Do not use E2E tests as a substitute for focused unit tests or to enumerate every validation error and expression variant.

## Choosing the level

- Put each assertion at the lowest level that can prove the relevant behavior reliably.
- Add a test at a higher level only when it covers an additional boundary or risk, such as generated routing, serialization, persistence semantics, or cross-component lifecycle behavior.
- Avoid testing the same input/output matrix at multiple levels. A higher-level test should cover a representative workflow, not repeat all lower-level cases.
- For shared Proc and Pool behavior, cover common invariants in both bounded contexts where their implementations can diverge. Keep context-specific behavior and differences explicit rather than forcing artificial symmetry.
- For transaction atomicity, test orchestration and failure handling with fakes when that is sufficient; verify actual rollback or concurrency guarantees in `test/it` when they depend on PostgreSQL semantics.

## Test file organization

- Put each test function in its own `*_test.go` file. Name the file after the behavior or scenario under test; keep shared test infrastructure in `main_test.go` when it is package-wide.
