package router

import "go.laravel.com/web"

// Option configures a Router instance.
type Option func(*defaultRouter)

// WithMiddleware appends Laravel middleware to mounted ConnectRPC routes.
func WithMiddleware(mw ...web.Middleware) Option {
	return func(r *defaultRouter) {
		r.middleware = append(r.middleware, mw...)
	}
}
