package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/laravel-go-grpc/pkg/console"
)

func TestCommands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		wantNames []string
	}{
		{
			name:      "returns proto:install and proto:build",
			wantNames: []string{"proto:install", "proto:build"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmds := console.Commands(t.TempDir())
			require.Len(t, cmds, len(tt.wantNames))
			for i, want := range tt.wantNames {
				assert.Equal(t, want, cmds[i].Name())
			}
		})
	}
}
