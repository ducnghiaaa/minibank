// Package migrations embeds the security service SQL migrations into the binary.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
