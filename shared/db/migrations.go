// Package db is the database: the migrations, the queries and the code sqlc generates from them. The broker runs
// the control side's schema; the computer that hosts a project runs that and the records' schema for its records.
package db

import "embed"

// Migrations are four goose sets, each with its own version table: "migrations" (frozen at Frozen), "control"
// (broker and computers), "records" (computers only) and "broker" (broker only); storage.md has the order.
//
//go:embed all:migrations all:control all:records all:broker
var Migrations embed.FS

// Frozen is the last version of the shared set. A new migration goes into control/ or records/, never there.
const Frozen = 52
