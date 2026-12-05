package install_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/laravel-go-grpc/pkg/console/cmd/install"
)

func TestInstallCommand_Run(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		goMod   string
		preSeed bool
		args    []string
		check   func(t *testing.T, baseDir string)
	}{
		{
			name:  "defaults enable go and connect-go plugins",
			goMod: defaultGoMod,
			check: func(t *testing.T, baseDir string) {
				bufYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.yaml"),
				)
				require.NoError(t, err)
				assert.Contains(t, string(bufYAML), "version: v2")
				assert.Contains(
					t, string(bufYAML), "buf.build/googleapis/googleapis",
				)

				genYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
				want := `version: v2
managed:
  enabled: true
  disable:
    - module: buf.build/googleapis/googleapis
      file_option: go_package
  override:
    - file_option: go_package_prefix
      value: "example.com/testapp/genproto/go"
plugins:
  - local: protoc-gen-go
    out: "../genproto/go"
    opt: [paths=source_relative]
  - local: protoc-gen-connect-go
    out: "../genproto/go"
    opt: [paths=source_relative]
`
				assert.Equal(t, want, string(genYAML))
			},
		},
		{
			name:  "enables protoc-gen-es and custom out dir",
			goMod: defaultGoMod,
			args:  []string{"--out=gen", "--protoc-gen-es"},
			check: func(t *testing.T, baseDir string) {
				genYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
				content := string(genYAML)
				assert.Contains(
					t, content, `value: "example.com/testapp/gen/go"`,
				)
				assert.Contains(t, content, `out: "../gen/go"`)
				assert.Contains(t, content, "- local: protoc-gen-es")
				assert.Contains(t, content, `out: "../gen/ts"`)
				assert.Contains(
					t, content, "opt: [target=ts, import_extension=none]",
				)
			},
		},
		{
			name: "uses --go-module override without go.mod",
			args: []string{"--go-module=example.com/override"},
			check: func(t *testing.T, baseDir string) {
				genYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
				assert.Contains(
					t, string(genYAML),
					`value: "example.com/override/genproto/go"`,
				)
			},
		},
		{
			name:  "emits empty plugins list when all plugins disabled",
			goMod: defaultGoMod,
			args: []string{
				"--protoc-gen-go=false",
				"--protoc-gen-connect-go=false",
			},
			check: func(t *testing.T, baseDir string) {
				genYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
				assert.Equal(t, "version: v2\nplugins: []\n", string(genYAML))
			},
		},
		{
			name:    "overwrites existing files with --force",
			goMod:   defaultGoMod,
			preSeed: true,
			args: []string{
				"--force",
				"--protoc-gen-go=false",
				"--protoc-gen-connect-go=false",
				"--protoc-gen-es",
			},
			check: func(t *testing.T, baseDir string) {
				genYAML, err := os.ReadFile(
					filepath.Join(baseDir, "proto", "buf.gen.yaml"),
				)
				require.NoError(t, err)
				content := string(genYAML)
				assert.NotContains(t, content, "managed:")
				assert.NotContains(t, content, "protoc-gen-go")
				assert.Contains(t, content, "- local: protoc-gen-es")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			baseDir := createProtoProject(t, tt.goMod)
			if tt.preSeed {
				require.NoError(t, runInstall(t, baseDir))
			}

			err := runInstall(t, baseDir, tt.args...)
			require.NoError(t, err)
			tt.check(t, baseDir)
		})
	}

	errTests := []struct {
		name    string
		goMod   string
		preSeed bool
		args    []string
		wantErr error
	}{
		{
			name:    "empty out dir",
			goMod:   defaultGoMod,
			args:    []string{"--out="},
			wantErr: install.ErrEmptyOutDir,
		},
		{
			name:    "absolute out dir rejected",
			goMod:   defaultGoMod,
			args:    []string{"--out=/tmp/gen"},
			wantErr: install.ErrInvalidOutDir,
		},
		{
			name:    "escaping parent out dir rejected",
			goMod:   defaultGoMod,
			args:    []string{"--out=../outside"},
			wantErr: install.ErrInvalidOutDir,
		},
		{
			name:    "missing go.mod",
			wantErr: install.ErrMissingGoModule,
		},
		{
			name:    "go.mod missing module directive",
			goMod:   "go 1.27\n",
			wantErr: install.ErrMissingGoModule,
		},
		{
			name:    "invalid --go-module rejected",
			goMod:   defaultGoMod,
			args:    []string{"--go-module=bad module\ninjection"},
			wantErr: install.ErrMissingGoModule,
		},
		{
			name:    "already installed without --force",
			goMod:   defaultGoMod,
			preSeed: true,
			wantErr: install.ErrAlreadyInstalled,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			baseDir := createProtoProject(t, tt.goMod)
			if tt.preSeed {
				require.NoError(t, runInstall(t, baseDir))
			}

			err := runInstall(t, baseDir, tt.args...)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestInstallCommand_PackageJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		existing  string
		args      []string
		wantExist bool
		check     func(t *testing.T, raw string)
	}{
		{
			name:      "default run does not create package.json",
			wantExist: false,
		},
		{
			name:      "protoc-gen-es creates package.json when missing",
			args:      []string{"--protoc-gen-es"},
			wantExist: true,
			check: func(t *testing.T, raw string) {
				var pkg map[string]any
				require.NoError(t, json.Unmarshal([]byte(raw), &pkg))
				assert.Equal(t, true, pkg["private"])
				assert.Equal(t, "module", pkg["type"])

				deps, ok := pkg["dependencies"].(map[string]any)
				require.True(t, ok)
				assert.NotEmpty(t, deps["@bufbuild/protobuf"])
				assert.NotEmpty(t, deps["@connectrpc/connect"])
				assert.NotEmpty(t, deps["@connectrpc/connect-web"])
			},
		},
		{
			name: "protoc-gen-es merges missing deps preserving pinned versions",
			existing: `{
  "name": "my-app",
  "dependencies": {
    "alpinejs": "^3.15.0",
    "@connectrpc/connect": "^2.0.0"
  }
}
`,
			args:      []string{"--protoc-gen-es"},
			wantExist: true,
			check: func(t *testing.T, raw string) {
				var pkg map[string]any
				require.NoError(t, json.Unmarshal([]byte(raw), &pkg))
				assert.Equal(t, "my-app", pkg["name"])

				deps, ok := pkg["dependencies"].(map[string]any)
				require.True(t, ok)
				assert.Equal(t, "^3.15.0", deps["alpinejs"])
				assert.Equal(t, "^2.0.0", deps["@connectrpc/connect"])
				assert.NotEmpty(t, deps["@bufbuild/protobuf"])
				assert.NotEmpty(t, deps["@connectrpc/connect-web"])
			},
		},
		{
			name: "protoc-gen-es leaves package.json unchanged when complete",
			existing: `{"name":"keep-exact","dependencies":{` +
				`"@bufbuild/protobuf":"1.0.0",` +
				`"@connectrpc/connect":"1.0.0",` +
				`"@connectrpc/connect-web":"1.0.0"}}`,
			args:      []string{"--protoc-gen-es"},
			wantExist: true,
			check: func(t *testing.T, raw string) {
				assert.Contains(t, raw, `"name":"keep-exact"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			baseDir := createProtoProject(t, defaultGoMod)
			pkgPath := filepath.Join(baseDir, "package.json")
			if tt.existing != "" {
				err := os.WriteFile(pkgPath, []byte(tt.existing), 0o644)
				require.NoError(t, err)
			}

			err := runInstall(t, baseDir, tt.args...)
			require.NoError(t, err)

			data, err := os.ReadFile(pkgPath)
			if !tt.wantExist {
				assert.ErrorIs(t, err, os.ErrNotExist)
				return
			}
			require.NoError(t, err)
			tt.check(t, string(data))
		})
	}

	errTests := []struct {
		name     string
		existing string
		wantErr  error
	}{
		{
			name:     "malformed package.json returns ErrInvalidPackageJSON",
			existing: "{not valid json",
			wantErr:  install.ErrInvalidPackageJSON,
		},
		{
			name:     "non-object dependencies returns ErrInvalidPackageJSON",
			existing: `{"dependencies": ["bad"]}`,
			wantErr:  install.ErrInvalidPackageJSON,
		},
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			baseDir := createProtoProject(t, defaultGoMod)
			pkgPath := filepath.Join(baseDir, "package.json")
			err := os.WriteFile(pkgPath, []byte(tt.existing), 0o644)
			require.NoError(t, err)

			err = runInstall(t, baseDir, "--protoc-gen-es")
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
