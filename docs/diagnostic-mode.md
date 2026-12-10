# HTTP diagnostic mode

HTTP API errors use RFC 9457 Problem Details with the
`application/problem+json` media type. The standard fields are `type`,
`title`, `status`, `detail`, and `instance`.

Diagnostic tracing is configured at the application root:

```yaml
diagnostic:
  level: off # off | info | debug
```

The default is `off`. At `info`, each API request gets an isolated
in-memory OpenTelemetry root span and error details. At `debug`, nested
operation spans, events, and extended attributes are also captured. The
production reference configuration explicitly uses `off`; the
integration-test harness uses `debug`. Any other value is rejected during
application startup.

Components can add child spans with `diagnostic.StartSpan(ctx, name)`; the
returned context carries the span and must be passed through the existing
context chain. Record operation failures with
`diagnostic.RecordError(ctx, err)`. No exporter or external tracing backend
is configured.

Problem responses include a `diagnostics` extension when the level is
`info` or `debug`. Each span identifies its parent by `parentIndex`, an
index into the diagnostics array; trace and span identifiers are not exposed.
Diagnostic output is bounded to 64 spans, 32 events per span, 1 KiB per
attribute value, and 64 KiB of serialized diagnostics.

Diagnostic details can contain sensitive application data. Enable this mode
only in trusted integration-test environments; do not expose it to untrusted
clients. Sensitive-data filtering is intentionally outside the scope of this
implementation.
