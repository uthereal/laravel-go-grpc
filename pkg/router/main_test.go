package router_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

// testAppKey is a 32-byte zeroed key used by test Laravel applications.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

// newMountedAppHandler builds a real Laravel http.Handler with routes wired.
func newMountedAppHandler(
	t *testing.T, setup func(rt *routing.Router),
) http.Handler {
	t.Helper()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_ENV":        "testing",
			"APP_KEY":        testAppKey,
			"SESSION_DRIVER": "memory",
		}),
		Routes: laravel.Routes{
			Bare: func(rt *routing.Router, _ *config.Config) {
				setup(rt)
			},
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Close() })
	return app
}

// okHTTPHandler returns an http.Handler writing 200 OK and body text.
func okHTTPHandler(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Observed-Path", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	})
}
