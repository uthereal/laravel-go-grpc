package build_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/build"
)

func TestBuildCommand_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		installArgs []string
		buildArgs   []string
		withES      bool
		badLint     bool
		check       func(t *testing.T, baseDir string)
	}{
		{
			name: "builds go and connect-go with defaults",
			check: func(t *testing.T, baseDir string) {
				assert.FileExists(
					t, filepath.Join(baseDir, "proto", "buf.lock"),
				)
				assert.FileExists(
					t,
					filepath.Join(
						baseDir, "genproto", "go",
						"inspire", "inspire_service.pb.go",
					),
				)
				assert.FileExists(
					t,
					filepath.Join(
						baseDir, "genproto", "go", "inspire",
						"inspireconnect", "inspire_service.connect.go",
					),
				)
			},
		},
		{
			name:        "builds typescript when protoc-gen-es is installed",
			installArgs: []string{"--protoc-gen-es"},
			withES:      true,
			check: func(t *testing.T, baseDir string) {
				tsPath := filepath.Join(
					baseDir, "genproto", "ts",
					"inspire", "inspire_service_pb.ts",
				)
				assert.FileExists(t, tsPath)
				data, err := os.ReadFile(tsPath)
				require.NoError(t, err)
				assert.Contains(t, string(data), "InspireService")
			},
		},
		{
			name:      "skips lint when --lint=false",
			buildArgs: []string{"--lint=false"},
			badLint:   true,
			check: func(t *testing.T, baseDir string) {
				assert.FileExists(
					t,
					filepath.Join(
						baseDir, "genproto", "go", "bad", "bad.pb.go",
					),
				)
			},
		},
		{
			name:      "refreshes buf.lock when --deps=true",
			buildArgs: []string{"--deps=true"},
			check: func(t *testing.T, baseDir string) {
				assert.FileExists(
					t, filepath.Join(baseDir, "proto", "buf.lock"),
				)
				assert.FileExists(
					t,
					filepath.Join(
						baseDir, "genproto", "go",
						"inspire", "inspire_service.pb.go",
					),
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !hasBufToolchain(tt.withES) {
				t.Skip("buf or protoc plugins not installed in PATH")
			}

			baseDir := createProtoProject(t, !tt.badLint)
			if tt.badLint {
				writeLintViolationProtoTree(t, filepath.Join(baseDir, "proto"))
			}

			require.NoError(t, runInstall(t, baseDir, tt.installArgs...))
			require.NoError(t, runBuild(t, baseDir, tt.buildArgs...))
			tt.check(t, baseDir)
		})
	}

	errTests := []struct {
		name      string
		installed bool
		removeGen bool
		badLint   bool
		wantErr   error
	}{
		{
			name:      "not installed",
			installed: false,
			wantErr:   build.ErrNotInstalled,
		},
		{
			name:      "missing buf.gen.yaml",
			installed: true,
			removeGen: true,
			wantErr:   build.ErrNotInstalled,
		},
		{
			name:      "lint violation fails build",
			installed: true,
			badLint:   true,
			wantErr:   build.ErrBuildFailed,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.installed && !tt.removeGen && !hasBufToolchain(false) {
				t.Skip("buf or protoc plugins not installed in PATH")
			}

			baseDir := createProtoProject(t, !tt.badLint)
			if tt.badLint {
				writeLintViolationProtoTree(t, filepath.Join(baseDir, "proto"))
			}

			if tt.installed {
				require.NoError(t, runInstall(t, baseDir))
			}
			if tt.removeGen {
				err := os.Remove(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
			}

			err := runBuild(t, baseDir)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
