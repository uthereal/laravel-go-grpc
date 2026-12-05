// Package fs provides filesystem helper utilities used by laravel-go-grpc.
//
// Call [FileExists] to check whether a path exists on disk and refers to a
// regular file:
//
//	if fs.FileExists(filepath.Join(protoDir, "buf.yaml")) {
//		// ...
//	}
package fs

import "os"

// FileExists reports whether target exists and is a regular file.
func FileExists(target string) bool {
	info, err := os.Stat(target)
	if err != nil {
		return false
	}
	return info.Mode().IsRegular()
}
