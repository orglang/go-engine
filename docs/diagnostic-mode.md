# HTTP diagnostic mode

HTTP API errors use RFC 9457 Problem Details with the
`application/problem+json` media type. The standard fields are `type`,
`title`, `status`, `detail`, and `instance`.

Diagnostic tracing is opt-in through the application configuration:

```yaml
exchange:
  protocol:
    http:
      diagnostic_mode: true
```

The option defaults to `false`; the production reference configuration
explicitly keeps it disabled. The integration-test harness enables it.

When enabled, each API request gets an isolated in-memory OpenTelemetry
TracerProvider. Components can add child spans with
`diagnostic.StartSpan(ctx, name)`; the returned context carries the span and
must be passed through the existing context chain. Record operation failures
with `diagnostic.RecordError(ctx, err)`. No exporter or external tracing
backend is configured.

Problem responses include a `diagnostics` extension only when diagnostic
mode is enabled. Each span identifies its parent by `parentIndex`, an index
into the diagnostics array; trace and span identifiers are not exposed.
Diagnostic output is bounded to 64 spans, 32 events per span, 1 KiB per
attribute value, and 64 KiB of serialized diagnostics.

Diagnostic details can contain sensitive application data. Enable this mode
only in trusted integration-test environments; do not expose it to untrusted
clients. Sensitive-data filtering is intentionally outside the scope of this
implementation.
