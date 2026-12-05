package build

// defaultCommand implements laravel.Command for proto:build.
type defaultCommand struct {
	basePath string
	lint     bool
	deps     bool
}
