// Package migrations embeds the SQL schema so the server can apply it at startup.
package migrations

import _ "embed"

//go:embed 001_init.sql
var Schema string
