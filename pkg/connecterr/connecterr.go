// Package connecterr translates Laravel errors and HTTP status codes into
// typed [*connect.Error] and [connect.Code] values.
//
// Both [middleware.New] and [interceptor.New] delegate to [ToConnectError] and
// [StatusToConnectCode] so failures at the HTTP middleware layer and inside
// RPC handlers produce consistent protocol codes:
//
//	err := auth.Authorize(ctx, policies.UpdatePost(&post))
//	if err != nil {
//		return nil, connecterr.ToConnectError(err)
//	}
//
// [ToConnectError] preserves existing [*connect.Error] values, maps
// [context.Canceled] and [context.DeadlineExceeded] to their Connect codes,
// maps [auth.ErrUnauthenticated] to [connect.CodeUnauthenticated], and maps
// errors implementing StatusCode() int (such as *web.Error and *auth.Denial)
// through [StatusToConnectCode]. Unexpected errors and 5xx status errors
// return generic messages so internal details never leak to RPC clients.
//
// [middleware.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/middleware#New
// [interceptor.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/interceptor#New
package connecterr

import (
	"cmp"
	"context"
	"errors"
	"net/http"

	"connectrpc.com/connect"
	"go.laravel.com/auth"
)

// mapHTTPStatusToCode maps HTTP status codes to Connect error codes.
var mapHTTPStatusToCode = map[int]connect.Code{
	http.StatusBadRequest:            connect.CodeInvalidArgument,
	http.StatusUnauthorized:          connect.CodeUnauthenticated,
	http.StatusForbidden:             connect.CodePermissionDenied,
	http.StatusNotFound:              connect.CodeNotFound,
	http.StatusRequestTimeout:        connect.CodeDeadlineExceeded,
	http.StatusConflict:              connect.CodeAlreadyExists,
	http.StatusPreconditionFailed:    connect.CodeFailedPrecondition,
	http.StatusRequestEntityTooLarge: connect.CodeResourceExhausted,
	http.StatusUnprocessableEntity:   connect.CodeInvalidArgument,
	http.StatusTooManyRequests:       connect.CodeResourceExhausted,
	499:                              connect.CodeCanceled,
	http.StatusNotImplemented:        connect.CodeUnimplemented,
	http.StatusBadGateway:            connect.CodeUnavailable,
	http.StatusServiceUnavailable:    connect.CodeUnavailable,
	http.StatusGatewayTimeout:        connect.CodeDeadlineExceeded,
}

// ToConnectError converts a Laravel or Go error into a *connect.Error.
func ToConnectError(err error) *connect.Error {
	if err == nil {
		return nil
	}

	connectErr, ok := errors.AsType[*connect.Error](err)
	if ok {
		return connectErr
	}

	switch {
	case errors.Is(err, context.Canceled):
		return connect.NewError(connect.CodeCanceled, context.Canceled)
	case errors.Is(err, context.DeadlineExceeded):
		return connect.NewError(
			connect.CodeDeadlineExceeded, context.DeadlineExceeded,
		)
	case errors.Is(err, auth.ErrUnauthenticated):
		return connect.NewError(connect.CodeUnauthenticated, err)
	default:
		coded, hasStatus := errors.AsType[statusCoder](err)
		if hasStatus {
			status := coded.StatusCode()
			code := StatusToConnectCode(status)
			if status >= http.StatusInternalServerError {
				msg := cmp.Or(http.StatusText(status), "internal error")
				return connect.NewError(code, errors.New(msg))
			}
			return connect.NewError(code, coded)
		}
		return connect.NewError(
			connect.CodeInternal,
			errors.New(http.StatusText(http.StatusInternalServerError)),
		)
	}
}

// StatusToConnectCode maps an HTTP status code to its closest Connect code.
func StatusToConnectCode(status int) connect.Code {
	code, ok := mapHTTPStatusToCode[status]
	if ok {
		return code
	}

	if status >= 400 && status < 500 {
		return connect.CodeUnknown
	}

	return connect.CodeInternal
}
