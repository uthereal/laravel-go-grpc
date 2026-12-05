// Package console returns the proto:install and proto:build Laravel console
// commands provided by laravel-go-grpc.
//
// Individual command implementations live under pkg/console/cmd/install and
// pkg/console/cmd/build. Pass [Commands] to app.Commands:
//
//	app.Commands(console.Commands(basePath)...)
package console

import (
	"go.laravel.com"

	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/build"
	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/install"
)

// Commands returns all proto Laravel console commands bound to basePath.
func Commands(basePath string) []laravel.Command {
	return []laravel.Command{
		install.NewCommand(basePath),
		build.NewCommand(basePath),
	}
}
