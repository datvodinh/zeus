// Package db is the database: the migrations, the queries and the code sqlc generates from them. The broker runs
// it today; the computer that hosts a project runs the same schema for that project's records (ADR 0007).
package db

import "embed"

// Migrations are the goose migrations, in the folder "migrations".
//
//go:embed all:migrations
var Migrations embed.FS
