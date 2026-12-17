//go:build integration

package dbtest_test

import (
	"testing"

	"example.com/app/shared/db/dbtest"
)

func TestNewFailsWithTheStartHintWhenPostgresIsDown(t *testing.T) {
	t.Setenv("E2E_DATABASE_URL", "postgres://app:app-dev@127.0.0.1:1/app?sslmode=disable")
	rec := &recorder{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = recover() }()
		dbtest.New(rec)
	}()
	<-done
	if !rec.failed {
		t.Fatal("New did not fail the test")
	}
	const want = "docker compose -f e2e/compose.yaml up -d --wait postgres"
	if !contains(rec.msg, want) {
		t.Fatalf("message %q does not say %q", rec.msg, want)
	}
}
