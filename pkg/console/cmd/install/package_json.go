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
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false, false, fmt.Errorf(
				"failed to read %s -> %w", pkgPath, err,
			)
		}

		pkg := map[string]any{
			"private":      true,
			"type":         "module",
			"dependencies": connectWebDeps,
		}
		err = writePackageJSON(pkgPath, pkg)
		if err != nil {
			return false, false, err
		}
		return true, true, nil
	}

	var pkg map[string]any
	err = json.Unmarshal(data, &pkg)
	if err != nil || pkg == nil {
		return false, false, fmt.Errorf(
			"failed to parse %s -> %w",
			pkgPath, errors.Join(ErrInvalidPackageJSON, err),
		)
	}

	deps, err := extractDependencies(pkg, pkgPath)
	if err != nil {
		return false, false, err
	}

	for name, version := range connectWebDeps {
		if _, exists := deps[name]; !exists {
			deps[name] = version
			changed = true
		}
	}
	if !changed {
		return false, false, nil
	}

	pkg["dependencies"] = deps
	err = writePackageJSON(pkgPath, pkg)
	if err != nil {
		return false, false, err
	}
	return false, true, nil
}

// extractDependencies returns the dependencies map from pkg, initializing an
// empty map when the key is absent.
func extractDependencies(
	pkg map[string]any, pkgPath string,
) (map[string]any, error) {
	raw, exists := pkg["dependencies"]
	if !exists || raw == nil {
		return make(map[string]any, len(connectWebDeps)), nil
	}
	deps, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf(
			"dependencies field in %s must be an object -> %w",
			pkgPath, ErrInvalidPackageJSON,
		)
	}
	return deps, nil
}

// writePackageJSON marshals pkg with two-space indentation and writes it to
// pkgPath.
func writePackageJSON(pkgPath string, pkg map[string]any) error {
	out, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal %s -> %w", pkgPath, err)
	}
	out = append(out, '\n')

	err = os.WriteFile(pkgPath, out, 0o644)
	if err != nil {
		return fmt.Errorf("failed to write %s -> %w", pkgPath, err)
	}
	return nil
}
