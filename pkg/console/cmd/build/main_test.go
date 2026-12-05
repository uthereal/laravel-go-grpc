package build_test

import (
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/console"

	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/build"
	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/install"
)

// runCommand parses args into cmd and runs it with a silent console.
func runCommand(t *testing.T, cmd laravel.Command, args ...string) error {
	t.Helper()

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

// runInstall parses args into a fresh proto:install command and runs it.
func runInstall(t *testing.T, basePath string, args ...string) error {
	t.Helper()
	return runCommand(t, install.NewCommand(basePath), args...)
}

// runBuild parses args into a fresh proto:build command and runs it.
func runBuild(t *testing.T, basePath string, args ...string) error {
	t.Helper()
	return runCommand(t, build.NewCommand(basePath), args...)
}

// createProtoProject creates a temporary project directory with go.mod and
// optional sample proto files.
func createProtoProject(t *testing.T, withProto bool) string {
	t.Helper()

	baseDir := t.TempDir()
	err := os.WriteFile(
		filepath.Join(baseDir, "go.mod"),
		[]byte("module example.com/testapp\n\ngo 1.27\n"),
		0o644,
	)
	require.NoError(t, err)

	if withProto {
		writeSampleProtoTree(t, filepath.Join(baseDir, "proto"))
	}
	return baseDir
}

// writeSampleProtoTree writes a lint-clean proto3 service under protoDir.
func writeSampleProtoTree(t *testing.T, protoDir string) {
	t.Helper()

	pkgDir := filepath.Join(protoDir, "inspire")
	err := os.MkdirAll(pkgDir, 0o755)
	require.NoError(t, err)

	src := `syntax = "proto3";

package inspire;

service InspireService {
  rpc Quote(QuoteRequest) returns (QuoteResponse) {}
}

message QuoteRequest {}

message QuoteResponse {
  string quote = 1;
}
`
	err = os.WriteFile(
		filepath.Join(pkgDir, "inspire_service.proto"), []byte(src), 0o644,
	)
	require.NoError(t, err)
}

// writeLintViolationProtoTree writes a schema with a STANDARD lint violation.
func writeLintViolationProtoTree(t *testing.T, protoDir string) {
	t.Helper()

	pkgDir := filepath.Join(protoDir, "bad")
	err := os.MkdirAll(pkgDir, 0o755)
	require.NoError(t, err)

	src := `syntax = "proto3";

package bad;

message BadMsg {
  string BadField = 1;
}
`
	err = os.WriteFile(
		filepath.Join(pkgDir, "bad.proto"), []byte(src), 0o644,
	)
	require.NoError(t, err)
}

// hasBufToolchain reports whether buf and required protoc plugins are in PATH.
func hasBufToolchain(withES bool) bool {
	bins := make([]string, 0, 4)
	bins = append(bins, "buf", "protoc-gen-go", "protoc-gen-connect-go")
	if withES {
		bins = append(bins, "protoc-gen-es")
	}
	for _, bin := range bins {
		_, err := exec.LookPath(bin)
		if err != nil {
			return false
		}
	}
	return true
}
