package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/laravel-go-grpc/pkg/fs"
)

func TestFileExists(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	regularFile := filepath.Join(dir, "buf.yaml")
	err := os.WriteFile(regularFile, []byte("version: v2\n"), 0o644)
	require.NoError(t, err)

	tests := []struct {
		name   string
		target string
		want   bool
	}{
		{
			name:   "existing regular file",
			target: regularFile,
			want:   true,
		},
		{
			name:   "existing directory returns false",
			target: dir,
			want:   false,
		},
		{
			name:   "missing path returns false",
			target: filepath.Join(dir, "missing.yaml"),
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, fs.FileExists(tt.target))
		})
	}
}
