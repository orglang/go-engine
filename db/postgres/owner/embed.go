package owner

import "embed"

// FS contains the PostgreSQL owner schema migrations.
//
//go:embed *.sql
var FS embed.FS
