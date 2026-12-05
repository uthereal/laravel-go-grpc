package grpc_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"github.com/uthereal/laravel-go-grpc"
)

// testAppKey is a 32-byte zeroed key used by test Laravel applications.
const testAppKey = "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="

func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
	}{
		{name: "constructs package"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.NotNil(t, grpc.New())
		})
	}
}

func TestPackage_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cmdLine string
		wantOut string
	}{
		{
			name:    "exposes proto:install command",
			cmdLine: "proto:install --help",
			wantOut: "--protoc-gen-es",
		},
		{
			name:    "exposes proto:build command",
			cmdLine: "proto:build --help",
			wantOut: "--lint",
		},
	}

	errTests := []struct {
		name    string
		wantErr error
	}{
		{
			name:    "nil registrar returns error",
			wantErr: grpc.ErrNilRegistrar,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			pkg := grpc.New()

			reg := &laravel.Registrar{}
			require.NoError(t, pkg.Register(reg))
			require.NoError(t, pkg.Register(reg))

			client := laraveltest.New(t, laravel.Options{
				Env: config.NewEnv(map[string]string{
					"APP_ENV":        "testing",
					"APP_KEY":        testAppKey,
					"APP_BASE_PATH":  base,
					"SESSION_DRIVER": "memory",
				}),
				Packages: []laravel.Package{pkg},
			})
			res := client.Command(tt.cmdLine).AssertSuccessful()
			assert.Contains(t, res.Stdout, tt.wantOut)
		})
	}

	for _, tt := range errTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := grpc.New().Register(nil)
			require.Error(t, err)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
