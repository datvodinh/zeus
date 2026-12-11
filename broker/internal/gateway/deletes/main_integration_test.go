//go:build integration

package deletes

import (
	"flag"
	"os"
	"testing"
)

// Each test takes a database of its own: more than a few at a time and Postgres runs out of connections.
func TestMain(m *testing.M) {
	_ = flag.Set("test.parallel", "3")
	os.Exit(m.Run())
}
