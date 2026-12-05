// Package router mounts ConnectRPC service handlers onto a Laravel
// [*routing.Router].
//
// Construct a [Router] with [New], optionally attach Laravel middleware with
// [WithMiddleware], and register generated Connect handlers with [Router.Mount]
// or [Router.MountAll]:
//
//	path, handler := inspireconnect.NewInspireServiceHandler(
//		inspire.NewHandler(),
//		connect.WithInterceptors(interceptor.New()),
//	)
//
//	rpcRouter, err := router.New(route)
//	if err != nil {
//		return err
//	}
//	_, err = rpcRouter.Mount(router.Service{Path: path, Handler: handler})
//
// Each mounted service is registered at its canonical procedure path
// /<package>.<Service>/{method...} so every unary and streaming RPC dispatches
// through Laravel's middleware stack, preserving authentication, configuration,
// services, and tracing on the request context. Mount services on a root router
// (such as laravel.Routes.Bare) so gRPC, gRPC-Web, and Connect clients share
// the same paths.
//
// [New] prepends [middleware.New] ahead of any middleware passed via
// [WithMiddleware]. Middleware already attached to the parent route runs
// outside [middleware.New], so place [middleware.New] first on parent groups
// that perform authentication or throttling.
package router

import (
	"fmt"
	"path"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/uthereal/laravel-go-grpc/pkg/middleware"
)

// New constructs a Router backed by route with optional mount configuration.
func New(route *routing.Router, opts ...Option) (Router, error) {
	if route == nil {
		return nil, ErrNilRouter
	}

	r := &defaultRouter{
		route:      route,
		middleware: []web.Middleware{middleware.New()},
	}
	for _, opt := range opts {
		opt(r)
	}
	return r, nil
}

// Mount registers a ConnectRPC service on the Laravel router.
func (r *defaultRouter) Mount(service Service) (*routing.Route, error) {
	mounted, err := r.MountAll([]Service{service})
	if err != nil {
		return nil, err
	}
	return mounted[0], nil
}

// MountAll validates and mounts multiple ConnectRPC services atomically.
func (r *defaultRouter) MountAll(services []Service) ([]*routing.Route, error) {
	for _, svc := range services {
		switch {
		case svc.Path == "":
			return nil, fmt.Errorf(
				"failed to mount service %q -> %w", svc.Path, ErrEmptyPath,
			)
		case svc.Handler == nil:
			return nil, fmt.Errorf(
				"failed to mount service %q -> %w", svc.Path, ErrNilHandler,
			)
		}
	}

	target := r.route.Middleware(r.middleware...)
	mounted := make([]*routing.Route, len(services))
	for i, svc := range services {
		pattern := path.Join("/", svc.Path, "{method...}")
		mounted[i] = target.Handle(pattern, svc.Handler)
	}
	return mounted, nil
}
