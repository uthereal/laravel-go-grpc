package middleware_test

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/uthereal/laravel-go-grpc/pkg/middleware"
)

// testAppKey is a 32-byte zeroed key used by test Laravel applications.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// postRPC dispatches a POST /rpc request through middleware.New to handler.
func postRPC(
	t *testing.T, contentType string, handler web.Handler,
) *httptest.ResponseRecorder {
	t.Helper()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        testAppKey,
			"SESSION_DRIVER": "memory",
		}),
		Routes: laravel.Routes{
			Bare: func(rt *routing.Router, _ *config.Config) {
				rt.Middleware(middleware.New()).Post("/rpc", handler)
			},
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Close() })

	req := httptest.NewRequest(http.MethodPost, "/rpc", nil)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

// expectConnectJSON verifies a Connect unary JSON error response.
func expectConnectJSON(
	wantCode string,
) func(t *testing.T, rec *httptest.ResponseRecorder) {
	return func(t *testing.T, rec *httptest.ResponseRecorder) {
		t.Helper()
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")

		var payload struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		err := json.Unmarshal(rec.Body.Bytes(), &payload)
		require.NoError(t, err)
		assert.Equal(t, wantCode, payload.Code)
		assert.NotEmpty(t, payload.Message)
	}
}

// expectGRPCStatus verifies a gRPC or gRPC-Web status header or trailer.
func expectGRPCStatus(
	wantContentType string, wantStatus string,
) func(t *testing.T, rec *httptest.ResponseRecorder) {
	return func(t *testing.T, rec *httptest.ResponseRecorder) {
		t.Helper()
		res := rec.Result()
		defer func() { _ = res.Body.Close() }()

		assert.Contains(t, rec.Header().Get("Content-Type"), wantContentType)
		got := cmp.Or(
			res.Header.Get("Grpc-Status"), res.Trailer.Get("Grpc-Status"),
		)
		assert.Equal(t, wantStatus, got)
	}
}
