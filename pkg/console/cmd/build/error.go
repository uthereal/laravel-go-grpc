package build

import "errors"

// ErrNotInstalled indicates that proto/buf.yaml or proto/buf.gen.yaml is
// missing.
var ErrNotInstalled = errors.New(
	"proto config not installed (run proto:install)",
)

// ErrToolMissing indicates that the buf CLI binary is not in PATH.
var ErrToolMissing = errors.New("required buf binary not found in PATH")

// ErrBuildFailed indicates that a buf command exited with an error.
var ErrBuildFailed = errors.New("proto build failed")
