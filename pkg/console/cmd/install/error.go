package install

import "errors"

// ErrAlreadyInstalled indicates that proto/buf.yaml or buf.gen.yaml already
// exists.
var ErrAlreadyInstalled = errors.New(
	"proto config already exists (pass --force to overwrite)",
)

// ErrEmptyOutDir indicates that the generated output directory flag is empty.
var ErrEmptyOutDir = errors.New("output directory cannot be empty")

// ErrInvalidOutDir indicates that the output directory is not a local path.
var ErrInvalidOutDir = errors.New(
	"output directory must be a relative path inside the project",
)

// ErrMissingGoModule indicates that the Go module path cannot be resolved.
var ErrMissingGoModule = errors.New("go module path cannot be resolved")

// ErrToolMissing indicates that the go binary is not in PATH.
var ErrToolMissing = errors.New("required go binary not found in PATH")

// ErrInstallFailed indicates that go install exited with an error.
var ErrInstallFailed = errors.New("proto tool installation failed")

// ErrInvalidPackageJSON indicates that package.json could not be parsed as an
// object with a valid dependencies map.
var ErrInvalidPackageJSON = errors.New("invalid package.json")
