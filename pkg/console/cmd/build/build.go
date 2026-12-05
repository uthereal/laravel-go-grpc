// Package build implements the proto:build Laravel console command for
// linting Protobuf schemas and generating code from ./proto with Buf.
//
// Most applications register the command automatically via [grpc.New] in
// bootstrap/app.go or [console.Commands]. Call [NewCommand] directly when
// registering it manually:
//
//	app.Commands(build.NewCommand(basePath))
//
// [NewCommand] expects ./proto/buf.yaml and ./proto/buf.gen.yaml (created by
// proto:install). It runs buf dep update when proto/buf.lock is missing or
// --deps is passed, then runs buf lint and buf generate inside ./proto.
//
// [grpc.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc#New
// [console.Commands]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/console#Commands
package build

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"go.laravel.com"
	"go.laravel.com/console"

	"github.com/uthereal/laravel-go-grpc/pkg/fs"
)

// commandName is the Laravel console command name for compiling protos.
const commandName = "proto:build"

// commandDescription is the one-line summary shown in CLI help output.
const commandDescription = "Lint Protobuf schemas and generate code from " +
	"./proto with Buf"

// defaultProtoDir is the Buf root directory under the application base.
const defaultProtoDir = "proto"

// NewCommand constructs the proto:build Laravel console command.
func NewCommand(basePath string) laravel.Command {
	return &defaultCommand{
		basePath: basePath,
		lint:     true,
		deps:     false,
	}
}

// Name returns the console command name.
func (c *defaultCommand) Name() string {
	return commandName
}

// Description returns the one-line summary shown in CLI help output.
func (c *defaultCommand) Description() string {
	return commandDescription
}

// Flags registers command-line flags onto flags.
func (c *defaultCommand) Flags(flags *flag.FlagSet) {
	flags.StringVar(
		&c.basePath, "base-path", c.basePath,
		"Application base directory",
	)
	flags.BoolVar(
		&c.lint, "lint", c.lint,
		"Run buf lint before generating code",
	)
	flags.BoolVar(
		&c.deps, "deps", c.deps,
		"Run buf dep update to refresh proto/buf.lock before generating code",
	)
}

// Run updates Buf dependencies when needed, lints schemas, and runs buf
// generate in ./proto.
func (c *defaultCommand) Run(
	ctx context.Context, con *console.Console,
) error {
	protoDir := filepath.Join(c.basePath, defaultProtoDir)

	switch {
	case !fs.FileExists(filepath.Join(protoDir, "buf.yaml")):
		return ErrNotInstalled
	case !fs.FileExists(filepath.Join(protoDir, "buf.gen.yaml")):
		return ErrNotInstalled
	}

	lockPath := filepath.Join(protoDir, "buf.lock")
	if c.deps || !fs.FileExists(lockPath) {
		con.Step("Updating Buf dependencies...")
		err := runBuf(ctx, protoDir, "dep", "update")
		if err != nil {
			return err
		}
	}

	if c.lint {
		con.Step("Linting Protobuf schemas...")
		err := runBuf(ctx, protoDir, "lint")
		if err != nil {
			return err
		}
	}

	con.Step("Generating Protobuf code...")
	err := runBuf(ctx, protoDir, "generate")
	if err != nil {
		return err
	}

	con.Success("Compiled Protobuf schemas from proto/.")
	return nil
}

// runBuf executes a buf subcommand inside dir and wraps failures with
// sentinels.
func runBuf(ctx context.Context, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, "buf", args...)
	cmd.Dir = dir

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	if err != nil {
		sentinel := ErrBuildFailed
		if errors.Is(err, exec.ErrNotFound) {
			sentinel = ErrToolMissing
		}

		action := "buf " + strings.Join(args, " ")
		detail := cmp.Or(errBuf.String(), outBuf.String())
		if detail != "" {
			return fmt.Errorf(
				"failed to execute %s (%s) -> %w",
				action, detail, errors.Join(sentinel, err),
			)
		}
		return fmt.Errorf(
			"failed to execute %s -> %w", action, errors.Join(sentinel, err),
		)
	}
	return nil
}
