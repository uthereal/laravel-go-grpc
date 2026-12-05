package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"go.laravel.com/auth"
	"go.laravel.com/web"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		contentType string
		handler     web.Handler
		wantStatus  int
		check       func(t *testing.T, rec *httptest.ResponseRecorder)
	}{
		{
			name:        "ok response passes through",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				return web.Text("ok")
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				assert.Equal(t, "ok", rec.Body.String())
			},
		},
		{
			name:        "non-rpc request passes through untouched",
			contentType: "text/html",
			handler: func(_ *web.Request) *web.Response {
				return web.Abort(http.StatusUnauthorized)
			},
			wantStatus: http.StatusUnauthorized,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				ct := rec.Header().Get("Content-Type")
				assert.NotContains(t, ct, "application/json")
			},
		},
		{
			name:        "connect unary unauthenticated",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(auth.ErrUnauthenticated)
			},
			wantStatus: http.StatusUnauthorized,
			check:      expectConnectJSON("unauthenticated"),
		},
		{
			name:        "connect unary denial not found",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(auth.DenyAsNotFound())
			},
			wantStatus: http.StatusNotFound,
			check:      expectConnectJSON("not_found"),
		},
		{
			name:        "connect unary rate limited preserves headers",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				res := web.Fail(&web.Error{
					Status:  http.StatusTooManyRequests,
					Message: "slow down",
				})
				res.Header.Set("Retry-After", "60")
				return res
			},
			wantStatus: http.StatusTooManyRequests,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				expectConnectJSON("resource_exhausted")(t, rec)
				assert.Equal(t, "60", rec.Header().Get("Retry-After"))
			},
		},
		{
			name:        "connect unary status-only 403",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				return &web.Response{Status: http.StatusForbidden}
			},
			wantStatus: http.StatusForbidden,
			check:      expectConnectJSON("permission_denied"),
		},
		{
			name:        "connect unary canceled error",
			contentType: "application/json",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(
					connect.NewError(connect.CodeCanceled, errors.New("stop")),
				)
			},
			wantStatus: 499,
			check:      expectConnectJSON("canceled"),
		},
		{
			name:        "grpc protocol writes grpc status header",
			contentType: "application/grpc",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(auth.ErrUnauthenticated)
			},
			wantStatus: http.StatusOK,
			check:      expectGRPCStatus("application/grpc", "16"),
		},
		{
			name:        "grpc-web protocol writes grpc status header",
			contentType: "application/grpc-web",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(auth.ErrUnauthenticated)
			},
			wantStatus: http.StatusOK,
			check:      expectGRPCStatus("application/grpc-web", "16"),
		},
		{
			name:        "connect streaming writes end-stream error frame",
			contentType: "application/connect+proto",
			handler: func(_ *web.Request) *web.Response {
				return web.Fail(auth.ErrUnauthenticated)
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, rec *httptest.ResponseRecorder) {
				ct := rec.Header().Get("Content-Type")
				assert.Contains(t, ct, "application/connect+proto")
				assert.Contains(
					t, rec.Body.String(), `"code":"unauthenticated"`,
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := postRPC(t, tt.contentType, tt.handler)
			assert.Equal(t, tt.wantStatus, rec.Code)
			tt.check(t, rec)
		})
	}
}
