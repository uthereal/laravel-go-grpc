package middleware

import (
	"net/http"

	"connectrpc.com/connect"
)

// defaultMiddleware implements web.Middleware using connect.ErrorWriter.
type defaultMiddleware struct {
	writer *connect.ErrorWriter
}

// headerCarrier matches Laravel errors that attach HTTP headers such as
// Retry-After.
type headerCarrier interface {
	error
	// Header returns the HTTP headers associated with the error.
	Header() http.Header
}
