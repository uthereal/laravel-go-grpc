package install_test

import (
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com/console"

	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/install"
)

// defaultGoMod is a minimal go.mod used by install tests.
const defaultGoMod = "module example.com/testapp\n\ngo 1.27\n"

// runInstall parses args into a fresh proto:install command and runs it.
func runInstall(t *testing.T, basePath string, args ...string) error {
	t.Helper()

	cmd := install.NewCommand(basePath)
	fs := flag.NewFlagSet(cmd.Name(), flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	flagger, ok := cmd.(interface{ Flags(*flag.FlagSet) })
	require.True(t, ok)
	flagger.Flags(fs)

	err := fs.Parse(args)
	require.NoError(t, err)

	con := console.New(nil, io.Discard, io.Discard)
	return cmd.Run(t.Context(), con)
}

// createProtoProject creates a temporary project directory with optional
// go.mod content.
func createProtoProject(t *testing.T, goMod string) string {
	t.Helper()

	baseDir := t.TempDir()
	if goMod != "" {
		err := os.WriteFile(
			filepath.Join(baseDir, "go.mod"), []byte(goMod), 0o644,
		)
		require.NoError(t, err)
	}
	return baseDir
}
