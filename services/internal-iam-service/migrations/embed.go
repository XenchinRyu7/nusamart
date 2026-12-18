package migrations

import "embed"

// FS embeds all SQL migration files for automatic startup schema bootstrap.
//
//go:embed *.sql
var FS embed.FS
