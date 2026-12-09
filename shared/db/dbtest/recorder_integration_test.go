//go:build integration

package dbtest_test

import (
	"fmt"
	"strings"
	"testing"
)

// recorder stands in for a test so a Fatalf can be observed instead of ending the real one.
type recorder struct {
	testing.TB
	failed bool
	msg    string
}

func (r *recorder) Helper() {}

func (r *recorder) Fatalf(format string, args ...any) {
	r.failed = true
	r.msg = fmt.Sprintf(format, args...)
	panic("fatal")
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
