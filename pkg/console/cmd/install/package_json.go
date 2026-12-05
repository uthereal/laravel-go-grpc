package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// packageJSONFile is the npm manifest filename at the application root.
const packageJSONFile = "package.json"

// connectWebDeps maps required Connect Web npm packages to their semver
// ranges when --protoc-gen-es is enabled.
var connectWebDeps = map[string]string{
	"@bufbuild/protobuf":      "^2.11.0",
	"@connectrpc/connect":     "^2.1.1",
	"@connectrpc/connect-web": "^2.1.1",
}

// syncPackageJSON creates package.json or merges missing Connect Web
// dependencies into an existing package.json under basePath.
func syncPackageJSON(
	basePath string,
) (created bool, changed bool, err error) {
	pkgPath := filepath.Join(basePath, packageJSONFile)
	data, err := os.ReadFile(pkgPath)

	var pkg map[string]any
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false, false, fmt.Errorf(
				"failed to read %s -> %w", pkgPath, err,
			)
		}
		pkg = map[string]any{
			"private":      true,
			"type":         "module",
			"dependencies": connectWebDeps,
		}
		created = true
		changed = true
	} else {
		err = json.Unmarshal(data, &pkg)
		if err != nil || pkg == nil {
			return false, false, fmt.Errorf(
				"failed to parse %s -> %w",
				pkgPath, errors.Join(ErrInvalidPackageJSON, err),
			)
		}

		var deps map[string]any
		raw, ok := pkg["dependencies"]
		if !ok || raw == nil {
			deps = make(map[string]any, len(connectWebDeps))
		} else {
			deps, ok = raw.(map[string]any)
			if !ok {
				return false, false, fmt.Errorf(
					"dependencies field in %s must be an object -> %w",
					pkgPath, ErrInvalidPackageJSON,
				)
			}
		}

		for name, version := range connectWebDeps {
			_, ok := deps[name]
			if !ok {
				deps[name] = version
				changed = true
			}
		}
		if !changed {
			return false, false, nil
		}
		pkg["dependencies"] = deps
	}

	out, err := json.Marshal(pkg)
	if err != nil {
		return false, false, fmt.Errorf(
			"failed to marshal %s -> %w", pkgPath, err,
		)
	}

	err = os.WriteFile(pkgPath, out, 0o644)
	if err != nil {
		return false, false, fmt.Errorf(
			"failed to write %s -> %w", pkgPath, err,
		)
	}
	return created, changed, nil
}
