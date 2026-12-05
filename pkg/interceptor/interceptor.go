// Package interceptor provides a ConnectRPC interceptor that translates
// Laravel errors returned from unary and streaming RPC handlers into typed
// [*connect.Error] values.
//
// Pass [New] to [connect.WithInterceptors] when constructing a generated
// Connect service handler so errors such as *auth.Denial, *web.Error, or
// auth.ErrUnauthenticated are converted through [connecterr.ToConnectError]
// before Connect writes the response:
//
//	path, handler := inspireconnect.NewInspireServiceHandler(
//		inspire.NewHandler(),
//		connect.WithInterceptors(interceptor.New()),
//	)
//
// Because Connect handlers stream directly to the underlying HTTP response
// writer, Laravel HTTP middleware cannot inspect errors returned inside an RPC
// method. Pair [New] with [middleware.New] to cover both upstream HTTP
// middleware failures and in-handler RPC errors.
//
// [middleware.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/middleware#New
package interceptor

import (
	"context"

	"connectrpc.com/connect"

	"github.com/uthereal/laravel-go-grpc/pkg/connecterr"
)

// New returns a Connect interceptor translating unary and streaming handler
// errors through connecterr.ToConnectError.
func New() connect.Interceptor {
	return &defaultInterceptor{}
}

// WrapUnary translates errors returned by unary RPC handlers.
func (i *defaultInterceptor) WrapUnary(
	next connect.UnaryFunc,
) connect.UnaryFunc {
	return func(
		ctx context.Context, req connect.AnyRequest,
	) (connect.AnyResponse, error) {
		res, err := next(ctx, req)
		if err != nil {
			return nil, connecterr.ToConnectError(err)
		}
		return res, nil
	}
}

// WrapStreamingClient passes client streaming calls through unchanged.
func (i *defaultInterceptor) WrapStreamingClient(
	next connect.StreamingClientFunc,
) connect.StreamingClientFunc {
	return next
}

// WrapStreamingHandler translates errors returned by streaming RPC handlers.
func (i *defaultInterceptor) WrapStreamingHandler(
	next connect.StreamingHandlerFunc,
) connect.StreamingHandlerFunc {
	return func(
		ctx context.Context, conn connect.StreamingHandlerConn,
	) error {
		err := next(ctx, conn)
		if err != nil {
			return connecterr.ToConnectError(err)
		}
		return nil
	}
}
