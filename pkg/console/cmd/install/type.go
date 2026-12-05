package install

// defaultCommand implements laravel.Command for proto:install.
type defaultCommand struct {
	basePath      string
	outDir        string
	goModule      string
	withGo        bool
	withConnectGo bool
	withES        bool
	installTools  bool
	force         bool
}

// bufGenData holds template values for rendering proto/buf.gen.yaml.
type bufGenData struct {
	GoPackagePrefix string
	GoOut           string
	TSOut           string
	WithGo          bool
	WithConnectGo   bool
	WithES          bool
}
