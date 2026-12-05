package router_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/routing"

	"github.com/uthereal/laravel-go-grpc/pkg/router"
)

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		opts []router.Option
	}{
		{name: "default router"},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{name: "nil router", wantErr: router.ErrNilRouter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r, err := router.New(routing.New(), tt.opts...)
			require.NoError(t, err)
			assert.NotNil(t, r)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r, err := router.New(nil)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Nil(t, r)
		})
	}
}

func TestRouter_Mount(t *testing.T) {
	t.Parallel()

	okHandler := okHTTPHandler("mounted")

	tests := []struct {
		name        string
		path        string
		reqPath     string
		wantSubPath string
	}{
		{
			name:        "standard trailing slash connect path",
			path:        "/inspire.InspireService/",
			reqPath:     "/inspire.InspireService/DrawQuote",
			wantSubPath: "/inspire.InspireService/DrawQuote",
		},
		{
			name:        "connect path without leading or trailing slash",
			path:        "inspire.InspireService",
			reqPath:     "/inspire.InspireService/DrawQuote",
			wantSubPath: "/inspire.InspireService/DrawQuote",
		},
	}

	errTests := []struct {
		name    string
		path    string
		handler http.Handler
		wantErr error
	}{
		{
			name:    "empty path",
			path:    "",
			handler: okHandler,
			wantErr: router.ErrEmptyPath,
		},
		{
			name:    "nil handler",
			path:    "/inspire.InspireService/",
			handler: nil,
			wantErr: router.ErrNilHandler,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newMountedAppHandler(t, func(rt *routing.Router) {
				rpcRouter, err := router.New(rt)
				require.NoError(t, err)

				mounted, err := rpcRouter.Mount(router.Service{
					Path:    tt.path,
					Handler: okHandler,
				})
				require.NoError(t, err)
				require.NotNil(t, mounted)
			})

			req := httptest.NewRequest(http.MethodPost, tt.reqPath, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, tt.wantSubPath, rec.Header().Get("X-Observed-Path"))
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rpcRouter, err := router.New(routing.New())
			require.NoError(t, err)

			_, err = rpcRouter.Mount(router.Service{
				Path:    tt.path,
				Handler: tt.handler,
			})
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestRouter_MountAll(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		services []router.Service
		wantLen  int
	}{
		{
			name: "mounts multiple services",
			services: []router.Service{
				{Path: "/svc.One/", Handler: okHTTPHandler("one")},
				{Path: "/svc.Two/", Handler: okHTTPHandler("two")},
			},
			wantLen: 2,
		},
	}

	errTests := []struct {
		name     string
		services []router.Service
		wantErr  error
	}{
		{
			name: "fails on invalid service entry",
			services: []router.Service{
				{Path: "/svc.One/", Handler: okHTTPHandler("one")},
				{Path: "", Handler: okHTTPHandler("bad")},
			},
			wantErr: router.ErrEmptyPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rpcRouter, err := router.New(routing.New())
			require.NoError(t, err)

			routes, err := rpcRouter.MountAll(tt.services)
			require.NoError(t, err)
			assert.Len(t, routes, tt.wantLen)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rt := routing.New()
			rpcRouter, err := router.New(rt)
			require.NoError(t, err)

			_, err = rpcRouter.MountAll(tt.services)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Empty(t, rt.Routes())
		})
	}
}
