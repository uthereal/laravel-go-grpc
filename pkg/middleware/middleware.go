// Package middleware provides Laravel HTTP middleware that translates upstream
// framework errors into protocol-native Connect, gRPC, or gRPC-Web responses.
//
// [router.New] attaches [New] automatically when mounting ConnectRPC services.
// Attach [New] ahead of authentication, authorization, or throttling
// middleware on a route group so failures produced before the Connect handler
// runs serialize in the client's RPC protocol instead of HTML redirects:
//
//	rpcGroup := route.Middleware(
//		middleware.New(),
//		auth.Via(tokenGuard),
//		auth.Authenticate{},
//	)
//
// [New] delegates error formatting to [connect.NewErrorWriter] through
// [web.WrapHandler], so Connect unary, Connect streaming, gRPC, and gRPC-Web
// clients each receive their expected wire format, status codes, headers, and
// trailers. Non-RPC requests (where ErrorWriter.IsSupported reports false)
// pass through untouched.
//
// When a downstream middleware or handler returns a failed [*web.Response]
// carrying a cause error, [New] converts it with [connecterr.ToConnectError]
// and preserves response and error headers such as Retry-After. Status-only
// responses with status 400 or higher map through
// [connecterr.StatusToConnectCode] using standard HTTP status text.
//
// [router.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/router#New
package middleware

import (
	"errors"
	"maps"
	"net/http"

	"connectrpc.com/connect"
	"go.laravel.com/web"

	"github.com/uthereal/laravel-go-grpc/pkg/connecterr"
)

// New constructs middleware translating Laravel failures into RPC errors.
func New(opts ...connect.HandlerOption) web.Middleware {
	return &defaultMiddleware{
		writer: connect.NewErrorWriter(opts...),
	}
}

// Handle intercepts failed Laravel responses and writes protocol-native errors.
func (m *defaultMiddleware) Handle(
	r *web.Request, next web.Next,
) *web.Response {
	res := next(r)
	if res == nil || !m.writer.IsSupported(r.Request) {
		return res
	}

	var connectErr *connect.Error
	err := res.Cause()
	switch {
	case err != nil:
		connectErr = connecterr.ToConnectError(err)
		carrier, hasHeaders := errors.AsType[headerCarrier](err)
		if hasHeaders {
			maps.Copy(connectErr.Meta(), carrier.Header())
		}
	case res.Status >= http.StatusBadRequest:
		code := connecterr.StatusToConnectCode(res.Status)
		msg := http.StatusText(res.Status)
		connectErr = connect.NewError(code, errors.New(msg))
	default:
		return res
	}

	return web.WrapHandler(
		http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			maps.Copy(w.Header(), res.Header)
			_ = m.writer.Write(w, req, connectErr)
		}),
	)(r)
}
