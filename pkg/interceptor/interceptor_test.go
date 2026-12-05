package interceptor_test

import (
	"context"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/auth"

	"github.com/uthereal/laravel-go-grpc/pkg/interceptor"
)

func TestNew(t *testing.T) {
	t.Parallel()

	ic := interceptor.New()

	tests := []struct {
		name string
		next connect.UnaryFunc
	}{
		{
			name: "passes successful unary response through",
			next: func(
				_ context.Context, _ connect.AnyRequest,
			) (connect.AnyResponse, error) {
				return nil, nil
			},
		},
	}

	errTests := []struct {
		name     string
		nextErr  error
		wantCode connect.Code
	}{
		{
			name:     "translates auth denial",
			nextErr:  auth.Deny("nope"),
			wantCode: connect.CodePermissionDenied,
		},
		{
			name:     "translates unauthenticated",
			nextErr:  auth.ErrUnauthenticated,
			wantCode: connect.CodeUnauthenticated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fn := ic.WrapUnary(tt.next)
			_, err := fn(t.Context(), nil)
			assert.NoError(t, err)
		})
	}

	for _, tt := range errTests {
		t.Run("unary "+tt.name, func(t *testing.T) {
			t.Parallel()
			fn := ic.WrapUnary(func(
				_ context.Context, _ connect.AnyRequest,
			) (connect.AnyResponse, error) {
				return nil, tt.nextErr
			})

			_, err := fn(t.Context(), nil)
			require.Error(t, err)
			assert.Equal(t, tt.wantCode, connect.CodeOf(err))
		})

		t.Run("streaming "+tt.name, func(t *testing.T) {
			t.Parallel()
			fn := ic.WrapStreamingHandler(func(
				_ context.Context, _ connect.StreamingHandlerConn,
			) error {
				return tt.nextErr
			})

			err := fn(t.Context(), nil)
			require.Error(t, err)
			assert.Equal(t, tt.wantCode, connect.CodeOf(err))
		})
	}
}
