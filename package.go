// Package grpc integrates Protocol Buffers, Buf, and ConnectRPC with Laravel
// for Go so your application can serve gRPC, gRPC-Web, and Connect RPCs on
// the same routes.
//
// Pass [New] to [laravel.Options] in bootstrap/app.go to register the
// proto:install and proto:build console commands on your application:
//
//	func Options() laravel.Options {
//		return laravel.Options{
//			Routes: laravel.Routes{Web: routes.Web, Bare: routes.API},
//			Packages: []laravel.Package{
//				grpc.New(),
//			},
//		}
//	}
//
// Supporting packages live under pkg/: mount RPC services onto Laravel routers
// with pkg/router, translate middleware failures into protocol-native errors
// with pkg/middleware, convert handler errors with pkg/interceptor and
// pkg/connecterr, or register the console commands directly with pkg/console.
//
// [laravel.Options]: https://pkg.go.dev/go.laravel.com#Options
package grpc

import (
	"errors"

	"go.laravel.com"

	"github.com/uthereal/laravel-go-grpc/pkg/console"
)

// defaultPackage implements laravel.Package for ConnectRPC and Buf tooling.
type defaultPackage struct{}

// ErrNilRegistrar indicates that a nil Laravel registrar was passed.
var ErrNilRegistrar = errors.New("laravel registrar cannot be nil")

// New returns a Laravel package that registers proto:install and proto:build.
func New() laravel.Package {
	return &defaultPackage{}
}

// Register registers the proto:install and proto:build console commands.
func (p *defaultPackage) Register(app *laravel.Registrar) error {
	if app == nil {
		return ErrNilRegistrar
	}

	basePath := ""
	if app.Config() != nil {
		basePath = app.Config().App.BasePath
	}

	app.Commands(console.Commands(basePath)...)
	return nil
}
