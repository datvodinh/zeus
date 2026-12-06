//go:build !apicheck

// Package apicheck checks the broker's plain HTTP against the OpenAPI specs in proto/openapi. A release build has
// none of it: Wrap hands the handler back as it is. The e2e tests build the broker with -tags apicheck (on.go).
package apicheck

import "net/http"

// Wrap returns h: checking is only in e2e builds.
func Wrap(_ string, h http.Handler) http.Handler { return h }
