// Package auth defines the authentication seam for a future SSO integration.
// v1 ships with a no-op provider; the server binds to localhost only.
package auth

import "net/http"

// Provider authenticates requests. NoOp allows all requests in v1.
type Provider interface {
	Middleware(next http.Handler) http.Handler
}

// NoOp is the default v1 auth provider (no authentication).
type NoOp struct{}

func (NoOp) Middleware(next http.Handler) http.Handler { return next }
