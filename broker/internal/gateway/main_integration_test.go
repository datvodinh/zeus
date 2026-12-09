//go:build integration

package gateway

import (
	"flag"
	"os"
	"testing"
)

// Every package's tests run at once and each test here takes a database of its own: more than a few at a time in
// one package and Postgres runs out of connections.
func TestMain(m *testing.M) {
	_ = flag.Set("test.parallel", "3")
	os.Exit(m.Run())
}
