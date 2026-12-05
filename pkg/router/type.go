package router

import (
	"net/http"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Router mounts ConnectRPC services onto a Laravel Go router.
type Router interface {
	// Mount registers a ConnectRPC service on the Laravel router.
	Mount(service Service) (*routing.Route, error)
	// MountAll registers multiple ConnectRPC services on the Laravel router.
	MountAll(services []Service) ([]*routing.Route, error)
}

// Service pairs a ConnectRPC service path with its generated http.Handler.
type Service struct {
	Path    string
	Handler http.Handler
}

// defaultRouter implements Router on top of a Laravel Go *routing.Router.
type defaultRouter struct {
	route      *routing.Router
	middleware []web.Middleware
}
