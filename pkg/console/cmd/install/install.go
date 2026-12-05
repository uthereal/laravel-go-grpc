// Package install implements the proto:install Laravel console command for
// scaffolding ./proto/buf.yaml and ./proto/buf.gen.yaml for Buf v2.
//
// Most applications register the command automatically via [grpc.New] in
// bootstrap/app.go or [console.Commands]. Call [NewCommand] directly when
// registering it manually:
//
//	app.Commands(install.NewCommand(basePath))
//
// By default, [NewCommand] enables protoc-gen-go and protoc-gen-connect-go,
// while protoc-gen-es is opt-in via --protoc-gen-es. Pass --install-tools to
// install buf and the selected plugins with go install (using
// github.com/uthereal/protoc-gen-es-wasm/cmd/protoc-gen-es so TypeScript
// generation needs no Node.js).
//
// [grpc.New]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc#New
// [console.Commands]: https://pkg.go.dev/github.com/uthereal/laravel-go-grpc/pkg/console#Commands
package install

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"text/template"

	"go.laravel.com"
	"go.laravel.com/console"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/uthereal/laravel-go-grpc/pkg/fs"
)

// commandName is the Laravel console command name for scaffolding Buf.
const commandName = "proto:install"

// commandDescription is the one-line summary shown in CLI help output.
const commandDescription = "Scaffold proto/buf.yaml and proto/buf.gen.yaml " +
	"for Buf v2"

// defaultProtoDir is the Buf root directory under the application base.
const defaultProtoDir = "proto"

// defaultOutDir is the default generated code directory under the app base.
const defaultOutDir = "genproto"

// defaultBufYAML is the Buf v2 configuration written to proto/buf.yaml.
//
//go:embed stubs/buf.yaml
var defaultBufYAML string

// defaultBufGenYAML is the template used to render proto/buf.gen.yaml.
//
//go:embed stubs/buf.gen.yaml.tmpl
var defaultBufGenYAML string

// NewCommand constructs the proto:install Laravel console command.
func NewCommand(basePath string) laravel.Command {
	return &defaultCommand{
		basePath:      basePath,
		outDir:        defaultOutDir,
		withGo:        true,
		withConnectGo: true,
		withES:        false,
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
	flags.StringVar(
		&c.outDir, "out", c.outDir,
		"Output directory relative to base path for generated code",
	)
	flags.StringVar(
		&c.goModule, "go-module", c.goModule,
		"Go module path override (defaults to module in go.mod)",
	)
	flags.BoolVar(
		&c.withGo, "protoc-gen-go", c.withGo,
		"Include protoc-gen-go plugin in proto/buf.gen.yaml",
	)
	flags.BoolVar(
		&c.withConnectGo, "protoc-gen-connect-go", c.withConnectGo,
		"Include protoc-gen-connect-go plugin in proto/buf.gen.yaml",
	)
	flags.BoolVar(
		&c.withES, "protoc-gen-es", c.withES,
		"Include protoc-gen-es plugin in proto/buf.gen.yaml",
	)
	flags.BoolVar(
		&c.installTools, "install-tools", c.installTools,
		"Install buf and selected protoc plugins via go install",
	)
	flags.BoolVar(
		&c.force, "force", c.force,
		"Overwrite existing proto/buf.yaml and proto/buf.gen.yaml files",
	)
}

// Run scaffolds proto/buf.yaml and proto/buf.gen.yaml and optionally installs
// tools.
func (c *defaultCommand) Run(
	ctx context.Context, con *console.Console,
) error {
	switch {
	case c.outDir == "":
		return ErrEmptyOutDir
	case !filepath.IsLocal(c.outDir):
		return ErrInvalidOutDir
	}

	protoDir := filepath.Join(c.basePath, defaultProtoDir)
	bufYAMLPath := filepath.Join(protoDir, "buf.yaml")
	bufGenPath := filepath.Join(protoDir, "buf.gen.yaml")

	if !c.force && (fs.FileExists(bufYAMLPath) || fs.FileExists(bufGenPath)) {
		return ErrAlreadyInstalled
	}

	goModule := c.goModule
	if goModule == "" {
		data, err := os.ReadFile(filepath.Join(c.basePath, "go.mod"))
		if err != nil {
			return fmt.Errorf(
				"failed to read go.mod -> %w",
				errors.Join(ErrMissingGoModule, err),
			)
		}

		goModule = modfile.ModulePath(data)
		if goModule == "" {
			return ErrMissingGoModule
		}
	}
	err := module.CheckImportPath(goModule)
	if err != nil {
		return fmt.Errorf(
			"invalid go module path %q -> %w",
			goModule, errors.Join(ErrMissingGoModule, err),
		)
	}

	genYAML, err := c.buildBufGenYAML(goModule)
	if err != nil {
		return fmt.Errorf("failed to render %s -> %w", bufGenPath, err)
	}

	err = os.MkdirAll(protoDir, 0o755)
	if err != nil {
		return fmt.Errorf("failed to create %s -> %w", protoDir, err)
	}

	err = os.WriteFile(bufYAMLPath, []byte(defaultBufYAML), 0o644)
	if err != nil {
		return fmt.Errorf("failed to write %s -> %w", bufYAMLPath, err)
	}

	err = os.WriteFile(bufGenPath, genYAML, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write %s -> %w", bufGenPath, err)
	}

	con.Successf("Created %s and %s.", bufYAMLPath, bufGenPath)

	if c.withES {
		created, changed, err := syncPackageJSON(c.basePath)
		if err != nil {
			return err
		}
		pkgPath := filepath.Join(c.basePath, packageJSONFile)
		switch {
		case created:
			con.Successf(
				"Created %s with Connect Web dependencies. "+
					"Install them with your JS package manager.",
				pkgPath,
			)
		case changed:
			con.Successf(
				"Updated %s with Connect Web dependencies. "+
					"Install them with your JS package manager.",
				pkgPath,
			)
		}
	}

	if c.installTools {
		err = c.runToolInstalls(ctx, con)
		if err != nil {
			return err
		}
	}
	return nil
}

// runToolInstalls executes go install for buf and each enabled protoc plugin.
func (c *defaultCommand) runToolInstalls(
	ctx context.Context, con *console.Console,
) error {
	tools := make([]string, 0, 4)
	tools = append(tools, "github.com/bufbuild/buf/cmd/buf@latest")
	if c.withGo {
		tools = append(
			tools, "google.golang.org/protobuf/cmd/protoc-gen-go@latest",
		)
	}
	if c.withConnectGo {
		tools = append(
			tools, "connectrpc.com/connect/cmd/protoc-gen-connect-go@latest",
		)
	}
	if c.withES {
		tools = append(
			tools,
			"github.com/uthereal/protoc-gen-es-wasm/cmd/protoc-gen-es@latest",
		)
	}

	for _, tool := range tools {
		con.Stepf("Installing %s...", tool)
		err := runGoInstall(ctx, c.basePath, tool)
		if err != nil {
			return err
		}
	}
	con.Successf("Installed %d proto tool(s).", len(tools))
	return nil
}

// runGoInstall executes go install for target inside dir.
func runGoInstall(ctx context.Context, dir string, target string) error {
	cmd := exec.CommandContext(ctx, "go", "install", target)
	cmd.Dir = dir

	var outBuf bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf

	err := cmd.Run()
	if err != nil {
		sentinel := ErrInstallFailed
		if errors.Is(err, exec.ErrNotFound) {
			sentinel = ErrToolMissing
		}

		detail := cmp.Or(errBuf.String(), outBuf.String())
		if detail != "" {
			return fmt.Errorf(
				"failed to install %s (%s) -> %w",
				target, detail, errors.Join(sentinel, err),
			)
		}
		return fmt.Errorf(
			"failed to install %s -> %w", target, errors.Join(sentinel, err),
		)
	}
	return nil
}

// buildBufGenYAML renders proto/buf.gen.yaml for the selected plugins.
func (c *defaultCommand) buildBufGenYAML(goModule string) ([]byte, error) {
	tmpl, err := template.New("buf.gen.yaml").Parse(defaultBufGenYAML)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to parse buf.gen.yaml template -> %w", err,
		)
	}

	outSlash := filepath.ToSlash(filepath.Clean(c.outDir))
	data := bufGenData{
		GoPackagePrefix: path.Join(goModule, outSlash, "go"),
		GoOut:           path.Join("..", outSlash, "go"),
		TSOut:           path.Join("..", outSlash, "ts"),
		WithGo:          c.withGo,
		WithConnectGo:   c.withConnectGo,
		WithES:          c.withES,
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to execute buf.gen.yaml template -> %w", err,
		)
	}
	return buf.Bytes(), nil
}
