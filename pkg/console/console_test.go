package console_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uthereal/laravel-go-grpc/pkg/console"
)

func TestCommands(t *testing.T) {
	t.Parallel()

	cmds := console.Commands(t.TempDir())
	require.Len(t, cmds, 2)
	assert.Equal(t, "proto:install", cmds[0].Name())
	assert.Equal(t, "proto:build", cmds[1].Name())
}
