package connecterr_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"connectrpc.com/connect"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"github.com/uthereal/laravel-go-grpc/pkg/connecterr"
)

func TestToConnectError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		wantNil  bool
		wantCode connect.Code
		forbid   string
	}{
		{
			name:    "nil error returns nil",
			err:     nil,
			wantNil: true,
		},
		{
			name: "existing connect error preserved",
			err: connect.NewError(
				connect.CodeAlreadyExists, errors.New("dup"),
			),
			wantCode: connect.CodeAlreadyExists,
		},
		{
			name:     "context canceled maps to canceled",
			err:      context.Canceled,
			wantCode: connect.CodeCanceled,
		},
		{
			name:     "context deadline exceeded maps to deadline exceeded",
			err:      context.DeadlineExceeded,
			wantCode: connect.CodeDeadlineExceeded,
		},
		{
			name:     "unauthenticated sentinel",
			err:      auth.ErrUnauthenticated,
			wantCode: connect.CodeUnauthenticated,
		},
		{
			name:     "policy denial defaults to permission denied",
			err:      auth.Deny("forbidden"),
			wantCode: connect.CodePermissionDenied,
		},
		{
			name:     "policy denial as not found",
			err:      auth.DenyAsNotFound(),
			wantCode: connect.CodeNotFound,
		},
		{
			name:     "web bad request error",
			err:      &web.Error{Status: http.StatusBadRequest, Message: "bad"},
			wantCode: connect.CodeInvalidArgument,
		},
		{
			name: "web too many requests error",
			err: &web.Error{
				Status:  http.StatusTooManyRequests,
				Message: "slow",
			},
			wantCode: connect.CodeResourceExhausted,
		},
		{
			name: "status 408 maps to deadline exceeded",
			err: stubStatusError{
				code: http.StatusRequestTimeout,
				msg:  "timeout",
			},
			wantCode: connect.CodeDeadlineExceeded,
		},
		{
			name: "status 413 maps to resource exhausted",
			err: stubStatusError{
				code: http.StatusRequestEntityTooLarge, msg: "too large",
			},
			wantCode: connect.CodeResourceExhausted,
		},
		{
			name:     "status 499 maps to canceled",
			err:      stubStatusError{code: 499, msg: "closed"},
			wantCode: connect.CodeCanceled,
		},
		{
			name: "custom statusCoder 409 maps to already exists",
			err: stubStatusError{
				code: http.StatusConflict,
				msg:  "conflict",
			},
			wantCode: connect.CodeAlreadyExists,
		},
		{
			name:     "unmapped 4xx status maps to unknown",
			err:      stubStatusError{code: http.StatusTeapot, msg: "teapot"},
			wantCode: connect.CodeUnknown,
		},
		{
			name: "5xx status sanitizes internal error message",
			err: stubStatusError{
				code: http.StatusServiceUnavailable,
				msg:  "secret db host unreachable",
			},
			wantCode: connect.CodeUnavailable,
			forbid:   "secret db host",
		},
		{
			name:     "unknown error defaults to sanitized internal",
			err:      errors.New("secret sql password"),
			wantCode: connect.CodeInternal,
			forbid:   "secret sql password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := connecterr.ToConnectError(tt.err)
			if tt.wantNil {
				assert.Nil(t, got)
				return
			}

			require.NotNil(t, got)
			assert.Equal(t, tt.wantCode, got.Code())
			if tt.forbid != "" {
				assert.NotContains(t, got.Message(), tt.forbid)
			}
		})
	}
}
